package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/evtim/sprachfreund-api/internal/auth"
	"github.com/evtim/sprachfreund-api/internal/domain"
	"github.com/evtim/sprachfreund-api/internal/repository"
)

// AuthService handles user registration, login, and token lifecycle.
type AuthService struct {
	userRepo    repository.UserRepository
	tokenRepo   repository.RefreshTokenRepository
	tokenMgr    *auth.TokenManager
	userService *UserService
	logger      *slog.Logger
}

// NewAuthService creates a new AuthService.
func NewAuthService(
	userRepo repository.UserRepository,
	tokenRepo repository.RefreshTokenRepository,
	tokenMgr *auth.TokenManager,
	userService *UserService,
	logger *slog.Logger,
) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		tokenRepo:   tokenRepo,
		tokenMgr:    tokenMgr,
		userService: userService,
		logger:      logger,
	}
}

// RegisterRequest holds the input for user registration.
type RegisterRequest struct {
	Email          string
	DisplayName    string
	NativeLanguage string
	Password       string
}

// LoginRequest holds the input for user login.
type LoginRequest struct {
	Email    string
	Password string
}

// TokenPair holds an access token and a refresh token.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"` // seconds
}

// Register creates a new user account, initialises their profile, and returns a token pair.
// Returns ConflictError if the email is already taken.
func (s *AuthService) Register(ctx context.Context, req RegisterRequest) (*domain.User, TokenPair, error) {
	if err := validateRegisterRequest(req); err != nil {
		return nil, TokenPair{}, err
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, TokenPair{}, err
	}

	if req.NativeLanguage == "" {
		req.NativeLanguage = "en"
	}

	user := &domain.User{
		ID:             uuid.New().String(),
		Email:          req.Email,
		DisplayName:    req.DisplayName,
		NativeLanguage: req.NativeLanguage,
		PasswordHash:   hash,
	}

	created, err := s.userRepo.Create(ctx, user)
	if err != nil {
		return nil, TokenPair{}, err
	}

	if err := s.userService.EnsureProfileExists(ctx, created.ID); err != nil {
		s.logger.ErrorContext(ctx, "failed to initialise profile after register",
			slog.String("user_id", created.ID),
			slog.String("error", err.Error()),
		)
	}

	pair, err := s.issueTokenPair(ctx, created.ID, created.Email, created.Role)
	if err != nil {
		return nil, TokenPair{}, err
	}

	s.logger.InfoContext(ctx, "user registered", slog.String("user_id", created.ID))
	return created, pair, nil
}

// Login validates credentials and returns a token pair.
// Always returns a generic error for wrong credentials to avoid leaking which field is wrong.
func (s *AuthService) Login(ctx context.Context, req LoginRequest) (*domain.User, TokenPair, error) {
	invalidCreds := &domain.ValidationError{Field: "credentials", Message: "invalid email or password"}

	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		var nfe *domain.NotFoundError
		if errors.As(err, &nfe) {
			return nil, TokenPair{}, invalidCreds
		}
		return nil, TokenPair{}, err
	}

	if user.PasswordHash == "" {
		return nil, TokenPair{}, invalidCreds
	}

	if err := auth.CheckPassword(req.Password, user.PasswordHash); err != nil {
		return nil, TokenPair{}, invalidCreds
	}

	pair, err := s.issueTokenPair(ctx, user.ID, user.Email, user.Role)
	if err != nil {
		return nil, TokenPair{}, err
	}

	s.logger.InfoContext(ctx, "user logged in", slog.String("user_id", user.ID))
	return user, pair, nil
}

// Refresh validates a refresh token, revokes it, and issues a new token pair (rotation).
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	tokenHash := auth.HashToken(refreshToken)

	stored, err := s.tokenRepo.GetByHash(ctx, tokenHash)
	if err != nil {
		return TokenPair{}, err
	}

	// Revoke the used token before issuing a new one.
	if err := s.tokenRepo.Revoke(ctx, tokenHash); err != nil {
		return TokenPair{}, err
	}

	user, err := s.userRepo.GetByID(ctx, stored.UserID)
	if err != nil {
		return TokenPair{}, err
	}

	pair, err := s.issueTokenPair(ctx, user.ID, user.Email, user.Role)
	if err != nil {
		return TokenPair{}, err
	}

	s.logger.InfoContext(ctx, "token refreshed", slog.String("user_id", user.ID))
	return pair, nil
}

// Logout revokes the given refresh token.
func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	tokenHash := auth.HashToken(refreshToken)
	return s.tokenRepo.Revoke(ctx, tokenHash)
}

// issueTokenPair generates a new access + refresh token pair and persists the refresh token hash.
func (s *AuthService) issueTokenPair(ctx context.Context, userID, email, role string) (TokenPair, error) {
	accessToken, err := s.tokenMgr.GenerateAccessToken(userID, email, role)
	if err != nil {
		return TokenPair{}, err
	}

	refreshToken, err := s.tokenMgr.GenerateRefreshToken()
	if err != nil {
		return TokenPair{}, err
	}

	expiresAt := time.Now().Add(30 * 24 * time.Hour)
	if err := s.tokenRepo.Create(ctx, userID, auth.HashToken(refreshToken), expiresAt); err != nil {
		return TokenPair{}, err
	}

	return TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int(s.tokenMgr.AccessTokenTTL().Seconds()),
	}, nil
}

// validateRegisterRequest checks required fields and constraints.
func validateRegisterRequest(req RegisterRequest) error {
	if req.DisplayName == "" {
		return &domain.ValidationError{Field: "display_name", Message: "must not be empty"}
	}
	if !strings.Contains(req.Email, "@") {
		return &domain.ValidationError{Field: "email", Message: "must be a valid email address"}
	}
	if len(req.Password) < 8 {
		return &domain.ValidationError{Field: "password", Message: "must be at least 8 characters"}
	}
	return nil
}
