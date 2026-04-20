package service

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"

	"github.com/evtim/sprachfreund-api/internal/domain"
	"github.com/evtim/sprachfreund-api/internal/repository"
)

// UserService provides business logic for user management and profile operations.
type UserService struct {
	userRepo repository.UserRepository
	logger   *slog.Logger
}

// NewUserService creates a new UserService with the given repository and logger.
func NewUserService(userRepo repository.UserRepository, logger *slog.Logger) *UserService {
	return &UserService{
		userRepo: userRepo,
		logger:   logger,
	}
}

// RegisterUser creates a new user account and initialises their profile and streak records.
// Returns a domain.ConflictError if the email is already taken.
func (s *UserService) RegisterUser(ctx context.Context, email, displayName, nativeLanguage string) (*domain.User, error) {
	if email == "" {
		return nil, &domain.ValidationError{Field: "email", Message: "must not be empty"}
	}
	if displayName == "" {
		return nil, &domain.ValidationError{Field: "display_name", Message: "must not be empty"}
	}
	if nativeLanguage == "" {
		nativeLanguage = "en"
	}

	user := &domain.User{
		ID:             uuid.New().String(),
		Email:          email,
		DisplayName:    displayName,
		NativeLanguage: nativeLanguage,
	}

	created, err := s.userRepo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	// Initialise blank profile and streak so downstream services never hit a missing record.
	if err := s.EnsureProfileExists(ctx, created.ID); err != nil {
		s.logger.ErrorContext(ctx, "failed to initialise user profile after registration",
			slog.String("user_id", created.ID),
			slog.String("error", err.Error()),
		)
	}

	slog.InfoContext(ctx, "user registered", slog.String("user_id", created.ID))
	return created, nil
}

// GetUser retrieves a user by their unique identifier.
// Returns a domain.NotFoundError if the user does not exist.
func (s *UserService) GetUser(ctx context.Context, userID string) (*domain.User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "user retrieved",
		slog.String("user_id", user.ID),
	)

	return user, nil
}

// UpdateUser updates the mutable fields of a user. Only non-nil fields are applied.
// Returns the updated user or a domain.NotFoundError if the user does not exist.
func (s *UserService) UpdateUser(ctx context.Context, userID string, displayName, nativeLang *string) (*domain.User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if displayName != nil {
		if *displayName == "" {
			return nil, &domain.ValidationError{Field: "display_name", Message: "must not be empty"}
		}
		user.DisplayName = *displayName
	}
	if nativeLang != nil {
		if *nativeLang == "" {
			return nil, &domain.ValidationError{Field: "native_language", Message: "must not be empty"}
		}
		user.NativeLanguage = *nativeLang
	}

	updated, err := s.userRepo.Update(ctx, user)
	if err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "user updated",
		slog.String("user_id", updated.ID),
	)

	return updated, nil
}

// GetProfile retrieves the proficiency profile and streak data for the given user.
// If no profile or streak exists yet, defaults are returned.
func (s *UserService) GetProfile(ctx context.Context, userID string) (*domain.UserProfile, *domain.UserStreak, error) {
	// Verify user exists.
	if _, err := s.userRepo.GetByID(ctx, userID); err != nil {
		return nil, nil, err
	}

	profile, err := s.userRepo.GetProfile(ctx, userID)
	if err != nil {
		var nfe *domain.NotFoundError
		if errors.As(err, &nfe) {
			profile = &domain.UserProfile{
				UserID:      userID,
				WeakSpots:   []domain.GrammarCategory{},
				Preferences: map[string]string{},
			}
		} else {
			return nil, nil, err
		}
	}

	streak, err := s.userRepo.GetStreak(ctx, userID)
	if err != nil {
		var nfe *domain.NotFoundError
		if errors.As(err, &nfe) {
			streak = &domain.UserStreak{
				UserID: userID,
			}
		} else {
			return nil, nil, err
		}
	}

	slog.InfoContext(ctx, "user profile retrieved",
		slog.String("user_id", userID),
	)

	return profile, streak, nil
}

// EnsureProfileExists creates default profile and streak records for the user if they do not exist.
func (s *UserService) EnsureProfileExists(ctx context.Context, userID string) error {
	_, err := s.userRepo.GetProfile(ctx, userID)
	if err != nil {
		var nfe *domain.NotFoundError
		if errors.As(err, &nfe) {
			profile := &domain.UserProfile{
				ID:          uuid.New().String(),
				UserID:      userID,
				WeakSpots:   []domain.GrammarCategory{},
				Preferences: map[string]string{},
			}
			if _, err := s.userRepo.UpsertProfile(ctx, profile); err != nil {
				return err
			}
		} else {
			return err
		}
	}

	_, err = s.userRepo.GetStreak(ctx, userID)
	if err != nil {
		var nfe *domain.NotFoundError
		if errors.As(err, &nfe) {
			streak := &domain.UserStreak{
				ID:     uuid.New().String(),
				UserID: userID,
			}
			if _, err := s.userRepo.UpsertStreak(ctx, streak); err != nil {
				return err
			}
		} else {
			return err
		}
	}

	return nil
}
