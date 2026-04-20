package repository

import (
	"context"
	"time"

	"github.com/evtim/sprachfreund-api/internal/domain"
)

// RefreshTokenRepository defines the data access interface for refresh token operations.
type RefreshTokenRepository interface {
	// Create stores a new hashed refresh token linked to a user.
	Create(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error
	// GetByHash retrieves a refresh token record by its hash.
	// Returns NotFoundError if not found, TokenExpiredError if revoked or expired.
	GetByHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error)
	// Revoke marks a refresh token as revoked by setting revoked_at.
	Revoke(ctx context.Context, tokenHash string) error
	// RevokeAllForUser revokes all active refresh tokens for the given user (used on logout-all).
	RevokeAllForUser(ctx context.Context, userID string) error
}
