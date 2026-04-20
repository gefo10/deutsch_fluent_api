package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/evtim/sprachfreund-api/internal/domain"
	"github.com/evtim/sprachfreund-api/internal/repository"
)

// ConversationService provides business logic for conversation session management.
type ConversationService struct {
	convRepo repository.ConversationRepository
	userRepo repository.UserRepository
	logger   *slog.Logger
}

// NewConversationService creates a new ConversationService with the given repositories and logger.
func NewConversationService(
	convRepo repository.ConversationRepository,
	userRepo repository.UserRepository,
	logger *slog.Logger,
) *ConversationService {
	return &ConversationService{
		convRepo: convRepo,
		userRepo: userRepo,
		logger:   logger,
	}
}

// StartConversation creates a new conversation session for the given user.
// If topicID is non-nil, the conversation is linked to that topic.
// Returns a domain.NotFoundError if the user does not exist.
func (s *ConversationService) StartConversation(ctx context.Context, userID string, topicID *string) (*domain.Conversation, error) {
	// Verify user exists.
	if _, err := s.userRepo.GetByID(ctx, userID); err != nil {
		return nil, err
	}

	conv := &domain.Conversation{
		ID:      uuid.New().String(),
		UserID:  userID,
		TopicID: topicID,
		Status:  domain.ConversationStatusActive,
	}

	created, err := s.convRepo.Create(ctx, conv)
	if err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "conversation started",
		slog.String("conversation_id", created.ID),
		slog.String("user_id", userID),
	)

	return created, nil
}

// GetConversation retrieves a conversation by ID along with all its messages.
// Returns a domain.NotFoundError if the conversation does not exist.
// Returns a domain.AuthorizationError if the ownerID does not match the conversation's user.
func (s *ConversationService) GetConversation(ctx context.Context, id, ownerID string) (*domain.Conversation, []*domain.Message, error) {
	conv, msgs, err := s.convRepo.GetByIDWithMessages(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	if conv.UserID != ownerID {
		return nil, nil, &domain.AuthorizationError{Message: "access denied"}
	}

	slog.InfoContext(ctx, "conversation retrieved",
		slog.String("conversation_id", conv.ID),
		slog.Int("message_count", len(msgs)),
	)

	return conv, msgs, nil
}

// AddMessage adds a new message to an active conversation.
// Returns a domain.ValidationError if the conversation is not active or if the role is invalid.
// Returns a domain.NotFoundError if the conversation does not exist.
// Returns a domain.AuthorizationError if the ownerID does not match the conversation's user.
func (s *ConversationService) AddMessage(ctx context.Context, conversationID, ownerID, role, content string, tokenCount *int) (*domain.Message, error) {
	conv, err := s.convRepo.GetByID(ctx, conversationID)
	if err != nil {
		return nil, err
	}

	if conv.UserID != ownerID {
		return nil, &domain.AuthorizationError{Message: "access denied"}
	}

	if conv.Status != domain.ConversationStatusActive {
		return nil, &domain.ValidationError{
			Field:   "conversation_id",
			Message: "conversation is not active",
		}
	}

	msgRole := domain.MessageRole(role)
	if !domain.ValidMessageRoles[msgRole] {
		return nil, &domain.ValidationError{
			Field:   "role",
			Message: "must be 'user' or 'assistant'",
		}
	}

	if content == "" {
		return nil, &domain.ValidationError{
			Field:   "content",
			Message: "must not be empty",
		}
	}

	nextSeq, err := s.convRepo.GetNextSequenceNumber(ctx, conversationID)
	if err != nil {
		return nil, err
	}

	msg := &domain.Message{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		Role:           msgRole,
		Content:        content,
		TokenCount:     tokenCount,
		SequenceNumber: nextSeq,
	}

	created, err := s.convRepo.AddMessage(ctx, msg)
	if err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "message added",
		slog.String("conversation_id", conversationID),
		slog.String("message_id", created.ID),
		slog.String("role", role),
		slog.Int("sequence_number", created.SequenceNumber),
	)

	return created, nil
}

// CompleteConversation marks a conversation as completed with the given proficiency score.
// It also updates the user's streak. Returns a domain.NotFoundError if the conversation
// does not exist, or a domain.ValidationError if the score is out of range or the
// conversation is not active. Returns a domain.AuthorizationError if the ownerID does
// not match the conversation's user.
func (s *ConversationService) CompleteConversation(ctx context.Context, id, ownerID string, score float64) (*domain.Conversation, error) {
	if score < 0 || score > 100 {
		return nil, &domain.ValidationError{
			Field:   "proficiency_score",
			Message: "must be between 0 and 100",
		}
	}

	conv, err := s.convRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if conv.UserID != ownerID {
		return nil, &domain.AuthorizationError{Message: "access denied"}
	}

	if conv.Status != domain.ConversationStatusActive {
		return nil, &domain.ValidationError{
			Field:   "conversation_id",
			Message: "conversation is not active",
		}
	}

	now := time.Now().UTC()
	conv.Status = domain.ConversationStatusCompleted
	conv.ProficiencyScore = &score
	conv.EndedAt = &now

	updated, err := s.convRepo.Update(ctx, conv)
	if err != nil {
		return nil, err
	}

	// Update streak (best-effort: log but don't fail the completion).
	if err := s.updateStreak(ctx, conv.UserID); err != nil {
		slog.ErrorContext(ctx, "failed to update streak",
			slog.String("user_id", conv.UserID),
			slog.String("error", err.Error()),
		)
	}

	// Award profile score for completing a conversation (best-effort).
	if err := s.userRepo.UpdateProfileScore(ctx, conv.UserID, 5); err != nil {
		slog.ErrorContext(ctx, "failed to update profile score after completion",
			slog.String("user_id", conv.UserID),
			slog.String("error", err.Error()),
		)
	}

	// Reward completing a session with +3 to all skill scores (best-effort).
	for _, field := range []string{"grammar_score", "vocabulary_score", "fluency_score"} {
		if err := s.userRepo.UpdateSkillScore(ctx, conv.UserID, field, 3); err != nil {
			slog.ErrorContext(ctx, "failed to update skill score after completion",
				slog.String("user_id", conv.UserID),
				slog.String("skill_field", field),
				slog.String("error", err.Error()),
			)
		}
	}

	slog.InfoContext(ctx, "conversation completed",
		slog.String("conversation_id", updated.ID),
		slog.Float64("proficiency_score", score),
	)

	return updated, nil
}

// ListUserConversations retrieves a paginated list of conversations for the given user.
// Returns a domain.NotFoundError if the user does not exist.
func (s *ConversationService) ListUserConversations(ctx context.Context, userID string, filter repository.ConversationFilter) ([]*domain.Conversation, int, error) {
	// Verify user exists.
	if _, err := s.userRepo.GetByID(ctx, userID); err != nil {
		return nil, 0, err
	}

	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	convs, total, err := s.convRepo.ListByUserID(ctx, userID, filter)
	if err != nil {
		return nil, 0, err
	}

	slog.InfoContext(ctx, "user conversations listed",
		slog.String("user_id", userID),
		slog.Int("count", len(convs)),
		slog.Int("total", total),
	)

	return convs, total, nil
}

// UpdateStreak is the public wrapper around updateStreak, allowing other services
// to trigger a streak update for the given user. It is safe to call best-effort
// (log and ignore errors) from callers such as TutorService.Chat.
func (s *ConversationService) UpdateStreak(ctx context.Context, userID string) error {
	return s.updateStreak(ctx, userID)
}

// updateStreak increments or resets the user's streak based on their last activity date.
// If the user practiced today, the streak is unchanged. If they practiced yesterday,
// the streak is incremented. Otherwise, the streak resets to 1.
func (s *ConversationService) updateStreak(ctx context.Context, userID string) error {
	streak, err := s.userRepo.GetStreak(ctx, userID)
	if err != nil {
		var nfe *domain.NotFoundError
		if errors.As(err, &nfe) {
			// Create a new streak record.
			now := time.Now().UTC()
			today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
			streak = &domain.UserStreak{
				ID:               uuid.New().String(),
				UserID:           userID,
				CurrentStreak:    1,
				LongestStreak:    1,
				LastActivityDate: &today,
			}
			_, err = s.userRepo.UpsertStreak(ctx, streak)
			return err
		}
		return err
	}

	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	if streak.LastActivityDate != nil {
		lastDate := time.Date(
			streak.LastActivityDate.Year(),
			streak.LastActivityDate.Month(),
			streak.LastActivityDate.Day(),
			0, 0, 0, 0, time.UTC,
		)

		daysSince := int(today.Sub(lastDate).Hours() / 24)
		switch {
		case daysSince == 0:
			// Already practiced today — no change needed.
			return nil
		case daysSince == 1:
			// Practiced yesterday — increment streak.
			streak.CurrentStreak++
		default:
			// Gap > 1 day — reset streak.
			streak.CurrentStreak = 1
		}
	} else {
		streak.CurrentStreak = 1
	}

	if streak.CurrentStreak > streak.LongestStreak {
		streak.LongestStreak = streak.CurrentStreak
	}
	streak.LastActivityDate = &today

	_, err = s.userRepo.UpsertStreak(ctx, streak)
	return err
}
