package domain

import "time"

// RefreshToken represents a stored refresh token record.
// Only the SHA-256 hash of the token is persisted — never the raw value.
type RefreshToken struct {
	ID        string
	UserID    string
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}
