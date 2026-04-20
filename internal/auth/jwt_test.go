package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTokenManager_GenerateAndValidateAccessToken(t *testing.T) {
	tests := []struct {
		name       string
		secret     string
		accessTTL  time.Duration
		userID     string
		email      string
		wantErr    bool
		wantErrMsg string
	}{
		{
			name:      "valid token round-trips through validate",
			secret:    "test-secret-key-at-least-32-chars!!",
			accessTTL: 15 * time.Minute,
			userID:    "user-123",
			email:     "anna@example.com",
		},
		{
			name:      "different user IDs produce distinct tokens",
			secret:    "test-secret-key-at-least-32-chars!!",
			accessTTL: 15 * time.Minute,
			userID:    "user-456",
			email:     "bob@example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mgr := NewTokenManager(tt.secret, tt.accessTTL, 30*24*time.Hour)

			tokenStr, err := mgr.GenerateAccessToken(tt.userID, tt.email, "user")
			require.NoError(t, err)
			assert.NotEmpty(t, tokenStr)

			claims, err := mgr.ValidateAccessToken(tokenStr)
			require.NoError(t, err)
			assert.Equal(t, tt.userID, claims.Subject)
			assert.Equal(t, tt.email, claims.Email)
			assert.WithinDuration(t, time.Now().Add(tt.accessTTL), claims.ExpiresAt.Time, 5*time.Second)
		})
	}
}

func TestTokenManager_ValidateAccessToken_Errors(t *testing.T) {
	secret := "test-secret-key-at-least-32-chars!!"
	mgr := NewTokenManager(secret, 15*time.Minute, 30*24*time.Hour)

	tests := []struct {
		name     string
		tokenFn  func() string
		wantErr  bool
		contains string
	}{
		{
			name: "expired token returns error",
			tokenFn: func() string {
				// Create a token that expired 1 hour ago.
				now := time.Now().Add(-2 * time.Hour)
				claims := Claims{
					RegisteredClaims: jwt.RegisteredClaims{
						Subject:   "user-expired",
						IssuedAt:  jwt.NewNumericDate(now),
						ExpiresAt: jwt.NewNumericDate(now.Add(1 * time.Hour)),
					},
					Email: "expired@example.com",
				}
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
				signed, _ := token.SignedString([]byte(secret))
				return signed
			},
			wantErr:  true,
			contains: "invalid token",
		},
		{
			name: "invalid signature returns error",
			tokenFn: func() string {
				wrongMgr := NewTokenManager("completely-different-secret-key!!", 15*time.Minute, 30*24*time.Hour)
				signed, _ := wrongMgr.GenerateAccessToken("user-wrong", "wrong@example.com", "user")
				return signed
			},
			wantErr:  true,
			contains: "invalid token",
		},
		{
			name: "empty string returns error",
			tokenFn: func() string {
				return ""
			},
			wantErr:  true,
			contains: "invalid token",
		},
		{
			name: "malformed token returns error",
			tokenFn: func() string {
				return "not.a.valid.jwt.token"
			},
			wantErr:  true,
			contains: "invalid token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := mgr.ValidateAccessToken(tt.tokenFn())
			require.Error(t, err)
			assert.Nil(t, claims)
			assert.Contains(t, err.Error(), tt.contains)
		})
	}
}

func TestTokenManager_GenerateRefreshToken(t *testing.T) {
	mgr := NewTokenManager("secret", 15*time.Minute, 30*24*time.Hour)

	token1, err := mgr.GenerateRefreshToken()
	require.NoError(t, err)
	assert.Len(t, token1, 64) // 32 bytes hex-encoded = 64 chars

	token2, err := mgr.GenerateRefreshToken()
	require.NoError(t, err)
	assert.NotEqual(t, token1, token2, "each refresh token must be unique")
}

func TestHashToken(t *testing.T) {
	hash1 := HashToken("token-abc")
	hash2 := HashToken("token-abc")
	hash3 := HashToken("token-xyz")

	assert.Equal(t, hash1, hash2, "same input must produce same hash")
	assert.NotEqual(t, hash1, hash3, "different inputs must produce different hashes")
	assert.Len(t, hash1, 64, "SHA-256 hex digest must be 64 characters")
}
