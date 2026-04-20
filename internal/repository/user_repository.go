package repository

import (
	"context"

	"github.com/evtim/sprachfreund-api/internal/domain"
)

// UserRepository defines the data access interface for user-related operations.
type UserRepository interface {
	// Create inserts a new user record and returns the persisted user.
	Create(ctx context.Context, user *domain.User) (*domain.User, error)
	// GetByID retrieves a user by their unique identifier.
	GetByID(ctx context.Context, id string) (*domain.User, error)
	// GetByEmail retrieves a user by their email address.
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	// Update persists changes to an existing user's mutable fields.
	Update(ctx context.Context, user *domain.User) (*domain.User, error)
	// GetProfile retrieves the proficiency profile for the given user.
	GetProfile(ctx context.Context, userID string) (*domain.UserProfile, error)
	// UpsertProfile creates or updates the proficiency profile for the given user.
	UpsertProfile(ctx context.Context, profile *domain.UserProfile) (*domain.UserProfile, error)
	// GetStreak retrieves the streak record for the given user.
	GetStreak(ctx context.Context, userID string) (*domain.UserStreak, error)
	// UpsertStreak creates or updates the streak record for the given user.
	UpsertStreak(ctx context.Context, streak *domain.UserStreak) (*domain.UserStreak, error)
	// UpdateProfileScore atomically adjusts a user's profile_score by delta, floored at 0.
	UpdateProfileScore(ctx context.Context, userID string, delta int) error
	// UpdateWeakSpots appends a grammar category to the user's weak_spots array, deduplicating entries.
	UpdateWeakSpots(ctx context.Context, userID string, category domain.GrammarCategory) error
	// UpdateSkillScore atomically adjusts a specific skill score (grammar_score, vocabulary_score, or fluency_score)
	// by delta, floored at 0. The field parameter must be one of the three valid score column names.
	UpdateSkillScore(ctx context.Context, userID string, field string, delta int) error
}
