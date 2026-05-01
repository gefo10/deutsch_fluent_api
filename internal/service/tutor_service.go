package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/evtim/sprachfreund-api/internal/domain"
	"github.com/evtim/sprachfreund-api/internal/repository"
	"github.com/evtim/sprachfreund-api/internal/tutor"
)

// TutorClient defines the interface for AI tutor operations.
// This enables mocking in tests.
type TutorClient interface {
	SendMessage(ctx context.Context, req tutor.TutorRequest) (tutor.TutorResponse, error)
	StreamMessage(ctx context.Context, req tutor.TutorRequest, emit tutor.StreamEmitter) (tutor.TutorResponse, error)
	ExtractCorrections(ctx context.Context, userMessage string, conversationContext []domain.Message) ([]tutor.ExtractedCorrection, error)
	GenerateSummary(ctx context.Context, messages []domain.Message, corrections []*domain.Correction) (string, error)
}

// ChatRequest holds the input data for a chat interaction with the tutor.
type ChatRequest struct {
	ConversationID string
	UserID         string
	Content        string
}

// ChatResponse holds the result of a chat interaction including the assistant's
// reply and any corrections found in the user's message.
type ChatResponse struct {
	AssistantMessage *domain.Message      `json:"assistant_message"`
	Corrections      []*domain.Correction `json:"corrections"`
}

// TutorService orchestrates sending a user message to the AI tutor,
// persisting the messages, and extracting corrections.
type TutorService struct {
	tutorClient    TutorClient
	convRepo       repository.ConversationRepository
	correctionRepo repository.CorrectionRepository
	userRepo       repository.UserRepository
	topicRepo      repository.TopicRepository
	convService    *ConversationService
	logger         *slog.Logger
}

// NewTutorService creates a new TutorService with the given dependencies.
func NewTutorService(
	tutorClient TutorClient,
	convRepo repository.ConversationRepository,
	correctionRepo repository.CorrectionRepository,
	userRepo repository.UserRepository,
	topicRepo repository.TopicRepository,
	convService *ConversationService,
	logger *slog.Logger,
) *TutorService {
	return &TutorService{
		tutorClient:    tutorClient,
		convRepo:       convRepo,
		correctionRepo: correctionRepo,
		userRepo:       userRepo,
		topicRepo:      topicRepo,
		convService:    convService,
		logger:         logger,
	}
}

// Chat sends a user message, gets the AI response, persists both messages,
// and extracts corrections for the user's message.
// Returns the assistant message and any corrections found.
func (s *TutorService) Chat(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	if req.Content == "" {
		return ChatResponse{}, &domain.ValidationError{
			Field:   "content",
			Message: "must not be empty",
		}
	}

	// 1. Load conversation + full message history.
	conv, msgs, err := s.convRepo.GetByIDWithMessages(ctx, req.ConversationID)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("loading conversation: %w", err)
	}

	if conv.Status != domain.ConversationStatusActive {
		return ChatResponse{}, &domain.ValidationError{
			Field:   "conversation_id",
			Message: "conversation is not active",
		}
	}

	// 2. Load user profile for system prompt personalization.
	profile, err := s.userRepo.GetProfile(ctx, req.UserID)
	if err != nil {
		// If profile not found, use nil (defaults will be used in prompt).
		var nfe *domain.NotFoundError
		if !errors.As(err, &nfe) {
			return ChatResponse{}, fmt.Errorf("loading user profile: %w", err)
		}
		profile = nil
	}

	// 2b. Load topic for system prompt context (if conversation has one).
	var topic *domain.Topic
	if conv.TopicID != nil && *conv.TopicID != "" {
		topic, err = s.topicRepo.GetByID(ctx, *conv.TopicID)
		if err != nil {
			// Topic not found is non-fatal — log and continue without topic context.
			var nfe *domain.NotFoundError
			if errors.As(err, &nfe) {
				s.logger.WarnContext(ctx, "topic not found for conversation",
					slog.String("conversation_id", req.ConversationID),
					slog.String("topic_id", *conv.TopicID),
				)
			} else {
				s.logger.ErrorContext(ctx, "failed to load topic",
					slog.String("conversation_id", req.ConversationID),
					slog.String("error", err.Error()),
				)
			}
			topic = nil
		}
	}

	// Convert message pointers to values for the tutor request.
	history := make([]domain.Message, 0, len(msgs))
	for _, m := range msgs {
		history = append(history, *m)
	}

	// 3. Call tutor to get assistant response.
	tutorResp, err := s.tutorClient.SendMessage(ctx, tutor.TutorRequest{
		UserProfile:         profile,
		Topic:               topic,
		ConversationHistory: history,
		NewUserMessage:      req.Content,
	})
	if err != nil {
		return ChatResponse{}, fmt.Errorf("tutor send message: %w", err)
	}

	// 4. Persist user message.
	userSeq, err := s.convRepo.GetNextSequenceNumber(ctx, req.ConversationID)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("getting next sequence number: %w", err)
	}
	userMsg := &domain.Message{
		ID:             uuid.New().String(),
		ConversationID: req.ConversationID,
		Role:           domain.MessageRoleUser,
		Content:        req.Content,
		SequenceNumber: userSeq,
	}
	if _, err := s.convRepo.AddMessage(ctx, userMsg); err != nil {
		return ChatResponse{}, fmt.Errorf("persisting user message: %w", err)
	}

	// 5. Persist assistant message.
	assistantSeq, err := s.convRepo.GetNextSequenceNumber(ctx, req.ConversationID)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("getting next sequence number: %w", err)
	}
	totalTokens := tutorResp.InputTokens + tutorResp.OutputTokens
	assistantMsg := &domain.Message{
		ID:             uuid.New().String(),
		ConversationID: req.ConversationID,
		Role:           domain.MessageRoleAssistant,
		Content:        tutorResp.Content,
		TokenCount:     &totalTokens,
		SequenceNumber: assistantSeq,
	}
	persistedAssistant, err := s.convRepo.AddMessage(ctx, assistantMsg)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("persisting assistant message: %w", err)
	}

	s.logger.InfoContext(ctx, "chat turn completed",
		slog.String("conversation_id", req.ConversationID),
		slog.String("user_id", req.UserID),
		slog.Int("input_tokens", tutorResp.InputTokens),
		slog.Int("output_tokens", tutorResp.OutputTokens),
	)

	// 5b. Update streak (best-effort: log error, don't fail the chat).
	if s.convService != nil {
		if err := s.convService.UpdateStreak(ctx, req.UserID); err != nil {
			s.logger.ErrorContext(ctx, "failed to update streak during chat",
				slog.String("user_id", req.UserID),
				slog.String("conversation_id", req.ConversationID),
				slog.String("error", err.Error()),
			)
		}
	}

	// 6. Extract corrections from the user message.
	extracted, err := s.tutorClient.ExtractCorrections(ctx, req.Content, history)
	if err != nil {
		// Log but don't fail the chat — corrections are best-effort.
		s.logger.ErrorContext(ctx, "failed to extract corrections",
			slog.String("conversation_id", req.ConversationID),
			slog.String("error", err.Error()),
		)
		return ChatResponse{
			AssistantMessage: persistedAssistant,
			Corrections:      nil,
		}, nil
	}

	// 7. Persist each extracted correction.
	var corrections []*domain.Correction
	for _, ec := range extracted {
		correction := &domain.Correction{
			ID:              uuid.New().String(),
			MessageID:       userMsg.ID,
			ConversationID:  req.ConversationID,
			UserID:          req.UserID,
			OriginalText:    ec.OriginalText,
			CorrectedText:   ec.CorrectedText,
			ExplanationDE:   ec.ExplanationDE,
			ExplanationEN:   ec.ExplanationEN,
			Severity:        ec.Severity,
			GrammarCategory: ec.GrammarCategory,
		}
		persisted, err := s.correctionRepo.Create(ctx, correction)
		if err != nil {
			s.logger.ErrorContext(ctx, "failed to persist correction",
				slog.String("conversation_id", req.ConversationID),
				slog.String("error", err.Error()),
			)
			continue
		}
		corrections = append(corrections, persisted)
	}

	s.logger.InfoContext(ctx, "corrections persisted",
		slog.String("conversation_id", req.ConversationID),
		slog.Int("correction_count", len(corrections)),
	)

	return ChatResponse{
		AssistantMessage: persistedAssistant,
		Corrections:      corrections,
	}, nil
}

// GenerateConversationSummary generates an AI summary for a completed conversation.
// If the conversation already has a summary, it returns the cached value.
// Otherwise, it loads messages and corrections, calls the tutor client to generate
// a summary, persists it on the conversation, and returns it.
func (s *TutorService) GenerateConversationSummary(ctx context.Context, conversationID string) (string, error) {
	conv, msgs, err := s.convRepo.GetByIDWithMessages(ctx, conversationID)
	if err != nil {
		return "", fmt.Errorf("loading conversation for summary: %w", err)
	}

	// Return cached summary if already set.
	if conv.Summary != nil && *conv.Summary != "" {
		return *conv.Summary, nil
	}

	corrections, err := s.correctionRepo.ListByConversationID(ctx, conversationID)
	if err != nil {
		return "", fmt.Errorf("loading corrections for summary: %w", err)
	}

	// Convert message pointers to values for the tutor client.
	msgValues := make([]domain.Message, 0, len(msgs))
	for _, m := range msgs {
		msgValues = append(msgValues, *m)
	}

	summary, err := s.tutorClient.GenerateSummary(ctx, msgValues, corrections)
	if err != nil {
		return "", fmt.Errorf("generating summary: %w", err)
	}

	// Persist the summary on the conversation.
	conv.Summary = &summary
	if _, err := s.convRepo.Update(ctx, conv); err != nil {
		s.logger.ErrorContext(ctx, "failed to persist conversation summary",
			slog.String("conversation_id", conversationID),
			slog.String("error", err.Error()),
		)
		// Return the summary even if persistence fails.
	}

	s.logger.InfoContext(ctx, "conversation summary generated",
		slog.String("conversation_id", conversationID),
	)

	return summary, nil
}

