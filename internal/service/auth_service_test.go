package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/evtim/sprachfreund-api/internal/auth"
	"github.com/evtim/sprachfreund-api/internal/domain"
)

// --- mock repos for auth tests ---

// mockUserRepoForAuth implements repository.UserRepository for auth service tests.
type mockUserRepoForAuth struct {
	createFn       func(ctx context.Context, user *domain.User) (*domain.User, error)
	getByIDFn      func(ctx context.Context, id string) (*domain.User, error)
	getByEmailFn   func(ctx context.Context, email string) (*domain.User, error)
	updateFn       func(ctx context.Context, user *domain.User) (*domain.User, error)
	getProfileFn   func(ctx context.Context, userID string) (*domain.UserProfile, error)
	upsertProfFn   func(ctx context.Context, profile *domain.UserProfile) (*domain.UserProfile, error)
	getStreakFn     func(ctx context.Context, userID string) (*domain.UserStreak, error)
	upsertStreakFn func(ctx context.Context, streak *domain.UserStreak) (*domain.UserStreak, error)
}

func (m *mockUserRepoForAuth) Create(ctx context.Context, user *domain.User) (*domain.User, error) {
	return m.createFn(ctx, user)
}
func (m *mockUserRepoForAuth) GetByID(ctx context.Context, id string) (*domain.User, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockUserRepoForAuth) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return m.getByEmailFn(ctx, email)
}
func (m *mockUserRepoForAuth) Update(ctx context.Context, user *domain.User) (*domain.User, error) {
	return m.updateFn(ctx, user)
}
func (m *mockUserRepoForAuth) GetProfile(ctx context.Context, userID string) (*domain.UserProfile, error) {
	if m.getProfileFn != nil {
		return m.getProfileFn(ctx, userID)
	}
	return nil, &domain.NotFoundError{Resource: "user_profile", ID: userID}
}
func (m *mockUserRepoForAuth) UpsertProfile(ctx context.Context, profile *domain.UserProfile) (*domain.UserProfile, error) {
	if m.upsertProfFn != nil {
		return m.upsertProfFn(ctx, profile)
	}
	return profile, nil
}
func (m *mockUserRepoForAuth) GetStreak(ctx context.Context, userID string) (*domain.UserStreak, error) {
	if m.getStreakFn != nil {
		return m.getStreakFn(ctx, userID)
	}
	return nil, &domain.NotFoundError{Resource: "user_streak", ID: userID}
}
func (m *mockUserRepoForAuth) UpsertStreak(ctx context.Context, streak *domain.UserStreak) (*domain.UserStreak, error) {
	if m.upsertStreakFn != nil {
		return m.upsertStreakFn(ctx, streak)
	}
	return streak, nil
}
func (m *mockUserRepoForAuth) UpdateProfileScore(_ context.Context, _ string, _ int) error {
	return nil
}
func (m *mockUserRepoForAuth) UpdateWeakSpots(_ context.Context, _ string, _ domain.GrammarCategory) error {
	return nil
}
func (m *mockUserRepoForAuth) UpdateSkillScore(_ context.Context, _ string, _ string, _ int) error {
	return nil
}

// mockTokenRepo implements repository.RefreshTokenRepository for auth service tests.
type mockTokenRepo struct {
	createFn           func(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error
	getByHashFn        func(ctx context.Context, tokenHash string) (*domain.RefreshToken, error)
	revokeFn           func(ctx context.Context, tokenHash string) error
	revokeAllForUserFn func(ctx context.Context, userID string) error
}

func (m *mockTokenRepo) Create(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	return m.createFn(ctx, userID, tokenHash, expiresAt)
}
func (m *mockTokenRepo) GetByHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
	return m.getByHashFn(ctx, tokenHash)
}
func (m *mockTokenRepo) Revoke(ctx context.Context, tokenHash string) error {
	return m.revokeFn(ctx, tokenHash)
}
func (m *mockTokenRepo) RevokeAllForUser(ctx context.Context, userID string) error {
	if m.revokeAllForUserFn != nil {
		return m.revokeAllForUserFn(ctx, userID)
	}
	return nil
}

// --- helpers ---

func newTestTokenManager() *auth.TokenManager {
	return auth.NewTokenManager("test-secret-key-at-least-32-chars!!", 15*time.Minute, 30*24*time.Hour)
}

func newTestAuthService(userRepo *mockUserRepoForAuth, tokenRepo *mockTokenRepo) *AuthService {
	logger := testLogger()
	userSvc := NewUserService(userRepo, logger)
	return NewAuthService(userRepo, tokenRepo, newTestTokenManager(), userSvc, logger)
}

// --- Register tests ---

func TestAuthService_Register(t *testing.T) {
	tests := []struct {
		name      string
		req       RegisterRequest
		createFn  func(ctx context.Context, user *domain.User) (*domain.User, error)
		wantErr   bool
		wantErrAs any // type to match via errors.As
	}{
		{
			name: "success",
			req: RegisterRequest{
				Email:       "anna@example.com",
				DisplayName: "Anna",
				Password:    "secureP@ss1",
			},
			createFn: func(_ context.Context, u *domain.User) (*domain.User, error) {
				return u, nil
			},
		},
		{
			name: "duplicate email returns conflict error",
			req: RegisterRequest{
				Email:       "taken@example.com",
				DisplayName: "Bob",
				Password:    "secureP@ss1",
			},
			createFn: func(_ context.Context, _ *domain.User) (*domain.User, error) {
				return nil, &domain.ConflictError{Resource: "user", Message: "email already exists"}
			},
			wantErr:   true,
			wantErrAs: &domain.ConflictError{},
		},
		{
			name: "missing display name returns validation error",
			req: RegisterRequest{
				Email:    "anna@example.com",
				Password: "secureP@ss1",
			},
			wantErr:   true,
			wantErrAs: &domain.ValidationError{},
		},
		{
			name: "short password returns validation error",
			req: RegisterRequest{
				Email:       "anna@example.com",
				DisplayName: "Anna",
				Password:    "short",
			},
			wantErr:   true,
			wantErrAs: &domain.ValidationError{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := &mockUserRepoForAuth{
				createFn: func(ctx context.Context, user *domain.User) (*domain.User, error) {
					if tt.createFn != nil {
						return tt.createFn(ctx, user)
					}
					return user, nil
				},
				getByIDFn: func(_ context.Context, id string) (*domain.User, error) {
					return &domain.User{ID: id}, nil
				},
				getByEmailFn: func(_ context.Context, _ string) (*domain.User, error) {
					return nil, &domain.NotFoundError{Resource: "user", ID: ""}
				},
				updateFn: func(_ context.Context, u *domain.User) (*domain.User, error) {
					return u, nil
				},
			}
			tokenRepo := &mockTokenRepo{
				createFn: func(_ context.Context, _, _ string, _ time.Time) error {
					return nil
				},
			}

			svc := newTestAuthService(userRepo, tokenRepo)
			user, pair, err := svc.Register(context.Background(), tt.req)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, user)
				assert.Empty(t, pair.AccessToken)
				if tt.wantErrAs != nil {
					assert.True(t, errors.As(err, &tt.wantErrAs), "expected error type %T", tt.wantErrAs)
				}
			} else {
				require.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, tt.req.Email, user.Email)
				assert.NotEmpty(t, pair.AccessToken)
				assert.NotEmpty(t, pair.RefreshToken)
				assert.Greater(t, pair.ExpiresIn, 0)
			}
		})
	}
}

// --- Login tests ---

func TestAuthService_Login(t *testing.T) {
	// Pre-hash a known password for the mock user.
	knownHash, _ := auth.HashPassword("correctHorse1")

	tests := []struct {
		name         string
		req          LoginRequest
		getByEmailFn func(ctx context.Context, email string) (*domain.User, error)
		wantErr      bool
		wantErrAs    any
	}{
		{
			name: "success",
			req:  LoginRequest{Email: "anna@example.com", Password: "correctHorse1"},
			getByEmailFn: func(_ context.Context, _ string) (*domain.User, error) {
				return &domain.User{
					ID:           "user-1",
					Email:        "anna@example.com",
					PasswordHash: knownHash,
				}, nil
			},
		},
		{
			name: "wrong password returns validation error",
			req:  LoginRequest{Email: "anna@example.com", Password: "wrongPassword1"},
			getByEmailFn: func(_ context.Context, _ string) (*domain.User, error) {
				return &domain.User{
					ID:           "user-1",
					Email:        "anna@example.com",
					PasswordHash: knownHash,
				}, nil
			},
			wantErr:   true,
			wantErrAs: &domain.ValidationError{},
		},
		{
			name: "unknown email returns validation error",
			req:  LoginRequest{Email: "ghost@example.com", Password: "anyPassword1"},
			getByEmailFn: func(_ context.Context, email string) (*domain.User, error) {
				return nil, &domain.NotFoundError{Resource: "user", ID: email}
			},
			wantErr:   true,
			wantErrAs: &domain.ValidationError{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := &mockUserRepoForAuth{
				getByEmailFn: tt.getByEmailFn,
				getByIDFn: func(_ context.Context, id string) (*domain.User, error) {
					return &domain.User{ID: id}, nil
				},
				createFn: func(_ context.Context, u *domain.User) (*domain.User, error) {
					return u, nil
				},
				updateFn: func(_ context.Context, u *domain.User) (*domain.User, error) {
					return u, nil
				},
			}
			tokenRepo := &mockTokenRepo{
				createFn: func(_ context.Context, _, _ string, _ time.Time) error {
					return nil
				},
			}

			svc := newTestAuthService(userRepo, tokenRepo)
			user, pair, err := svc.Login(context.Background(), tt.req)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, user)
				assert.Empty(t, pair.AccessToken)
				if tt.wantErrAs != nil {
					assert.True(t, errors.As(err, &tt.wantErrAs), "expected error type %T", tt.wantErrAs)
				}
			} else {
				require.NoError(t, err)
				assert.NotNil(t, user)
				assert.NotEmpty(t, pair.AccessToken)
				assert.NotEmpty(t, pair.RefreshToken)
			}
		})
	}
}

// --- Refresh tests ---

func TestAuthService_Refresh(t *testing.T) {
	tests := []struct {
		name        string
		token       string
		getByHashFn func(ctx context.Context, hash string) (*domain.RefreshToken, error)
		revokeFn    func(ctx context.Context, hash string) error
		getByIDFn   func(ctx context.Context, id string) (*domain.User, error)
		wantErr     bool
		wantErrAs   any
	}{
		{
			name:  "success — rotates token pair",
			token: "valid-refresh-token-hex",
			getByHashFn: func(_ context.Context, _ string) (*domain.RefreshToken, error) {
				return &domain.RefreshToken{
					ID:        "rt-1",
					UserID:    "user-1",
					ExpiresAt: time.Now().Add(24 * time.Hour),
				}, nil
			},
			revokeFn: func(_ context.Context, _ string) error { return nil },
			getByIDFn: func(_ context.Context, id string) (*domain.User, error) {
				return &domain.User{ID: id, Email: "anna@example.com"}, nil
			},
		},
		{
			name:  "expired token returns error",
			token: "expired-refresh-token-hex",
			getByHashFn: func(_ context.Context, _ string) (*domain.RefreshToken, error) {
				return nil, &domain.TokenExpiredError{}
			},
			wantErr:   true,
			wantErrAs: &domain.TokenExpiredError{},
		},
		{
			name:  "unknown token returns not found",
			token: "unknown-refresh-token-hex",
			getByHashFn: func(_ context.Context, _ string) (*domain.RefreshToken, error) {
				return nil, &domain.NotFoundError{Resource: "refresh_token", ID: ""}
			},
			wantErr:   true,
			wantErrAs: &domain.NotFoundError{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := &mockUserRepoForAuth{
				getByIDFn: func(ctx context.Context, id string) (*domain.User, error) {
					if tt.getByIDFn != nil {
						return tt.getByIDFn(ctx, id)
					}
					return &domain.User{ID: id, Email: "anna@example.com"}, nil
				},
				createFn: func(_ context.Context, u *domain.User) (*domain.User, error) {
					return u, nil
				},
				getByEmailFn: func(_ context.Context, _ string) (*domain.User, error) {
					return nil, &domain.NotFoundError{Resource: "user", ID: ""}
				},
				updateFn: func(_ context.Context, u *domain.User) (*domain.User, error) {
					return u, nil
				},
			}
			tokenRepo := &mockTokenRepo{
				getByHashFn: tt.getByHashFn,
				revokeFn: func(ctx context.Context, hash string) error {
					if tt.revokeFn != nil {
						return tt.revokeFn(ctx, hash)
					}
					return nil
				},
				createFn: func(_ context.Context, _, _ string, _ time.Time) error {
					return nil
				},
			}

			svc := newTestAuthService(userRepo, tokenRepo)
			pair, err := svc.Refresh(context.Background(), tt.token)

			if tt.wantErr {
				require.Error(t, err)
				assert.Empty(t, pair.AccessToken)
				if tt.wantErrAs != nil {
					assert.True(t, errors.As(err, &tt.wantErrAs), "expected error type %T", tt.wantErrAs)
				}
			} else {
				require.NoError(t, err)
				assert.NotEmpty(t, pair.AccessToken)
				assert.NotEmpty(t, pair.RefreshToken)
				assert.Greater(t, pair.ExpiresIn, 0)
			}
		})
	}
}

// --- Logout tests ---

func TestAuthService_Logout(t *testing.T) {
	tests := []struct {
		name     string
		token    string
		revokeFn func(ctx context.Context, hash string) error
		wantErr  bool
	}{
		{
			name:     "success",
			token:    "valid-refresh-token",
			revokeFn: func(_ context.Context, _ string) error { return nil },
		},
		{
			name:  "revoke failure propagates error",
			token: "bad-token",
			revokeFn: func(_ context.Context, _ string) error {
				return errors.New("database connection lost")
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := &mockUserRepoForAuth{
				createFn: func(_ context.Context, u *domain.User) (*domain.User, error) {
					return u, nil
				},
				getByIDFn: func(_ context.Context, id string) (*domain.User, error) {
					return &domain.User{ID: id}, nil
				},
				getByEmailFn: func(_ context.Context, _ string) (*domain.User, error) {
					return nil, &domain.NotFoundError{Resource: "user", ID: ""}
				},
				updateFn: func(_ context.Context, u *domain.User) (*domain.User, error) {
					return u, nil
				},
			}
			tokenRepo := &mockTokenRepo{
				revokeFn: tt.revokeFn,
				createFn: func(_ context.Context, _, _ string, _ time.Time) error {
					return nil
				},
			}

			svc := newTestAuthService(userRepo, tokenRepo)
			err := svc.Logout(context.Background(), tt.token)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
