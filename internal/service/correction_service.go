package service

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"github.com/evtim/sprachfreund-api/internal/domain"
	"github.com/evtim/sprachfreund-api/internal/repository"
)

// CreateCorrectionRequest holds the input data for creating a new correction.
type CreateCorrectionRequest struct {
	MessageID       string
	OriginalText    string
	CorrectedText   string
	ExplanationDE   string
	ExplanationEN   string
	Severity        domain.CorrectionSeverity
	GrammarCategory *domain.GrammarCategory
}

// CorrectionService provides business logic for grammar and vocabulary corrections.
type CorrectionService struct {
	correctionRepo repository.CorrectionRepository
	convRepo       repository.ConversationRepository
	userRepo       repository.UserRepository
	logger         *slog.Logger
}

// NewCorrectionService creates a new CorrectionService with the given repositories and logger.
func NewCorrectionService(
	correctionRepo repository.CorrectionRepository,
	convRepo repository.ConversationRepository,
	userRepo repository.UserRepository,
	logger *slog.Logger,
) *CorrectionService {
	return &CorrectionService{
		correctionRepo: correctionRepo,
		convRepo:       convRepo,
		userRepo:       userRepo,
		logger:         logger,
	}
}

// CreateCorrection validates and persists a new correction linked to a conversation.
// Returns a domain.NotFoundError if the conversation does not exist.
// Returns a domain.ValidationError if required fields are missing or invalid.
// Returns a domain.AuthorizationError if the ownerID does not match the conversation's user.
func (s *CorrectionService) CreateCorrection(ctx context.Context, conversationID, ownerID string, req CreateCorrectionRequest) (*domain.Correction, error) {
	// Verify conversation exists.
	conv, err := s.convRepo.GetByID(ctx, conversationID)
	if err != nil {
		return nil, err
	}

	if conv.UserID != ownerID {
		return nil, &domain.AuthorizationError{Message: "access denied"}
	}

	// Validate required fields.
	if req.MessageID == "" {
		return nil, &domain.ValidationError{Field: "message_id", Message: "must not be empty"}
	}
	if req.OriginalText == "" {
		return nil, &domain.ValidationError{Field: "original_text", Message: "must not be empty"}
	}
	if req.CorrectedText == "" {
		return nil, &domain.ValidationError{Field: "corrected_text", Message: "must not be empty"}
	}
	if req.ExplanationDE == "" {
		return nil, &domain.ValidationError{Field: "explanation_de", Message: "must not be empty"}
	}
	if req.ExplanationEN == "" {
		return nil, &domain.ValidationError{Field: "explanation_en", Message: "must not be empty"}
	}
	if !domain.ValidCorrectionSeverities[req.Severity] {
		return nil, &domain.ValidationError{Field: "severity", Message: "must be minor, major, or critical"}
	}

	correction := &domain.Correction{
		ID:              uuid.New().String(),
		MessageID:       req.MessageID,
		ConversationID:  conversationID,
		UserID:          conv.UserID,
		OriginalText:    req.OriginalText,
		CorrectedText:   req.CorrectedText,
		ExplanationDE:   req.ExplanationDE,
		ExplanationEN:   req.ExplanationEN,
		Severity:        req.Severity,
		GrammarCategory: req.GrammarCategory,
	}

	created, err := s.correctionRepo.Create(ctx, correction)
	if err != nil {
		return nil, err
	}

	// Decrement profile score by 1 for each correction (best-effort).
	if err := s.userRepo.UpdateProfileScore(ctx, conv.UserID, -1); err != nil {
		slog.ErrorContext(ctx, "failed to update profile score after correction",
			slog.String("user_id", conv.UserID),
			slog.String("error", err.Error()),
		)
	}

	// Update weak spots and skill scores based on grammar category (best-effort).
	if req.GrammarCategory != nil {
		if err := s.userRepo.UpdateWeakSpots(ctx, conv.UserID, *req.GrammarCategory); err != nil {
			slog.ErrorContext(ctx, "failed to update weak spots after correction",
				slog.String("user_id", conv.UserID),
				slog.String("grammar_category", string(*req.GrammarCategory)),
				slog.String("error", err.Error()),
			)
		}

		skillField := grammarCategoryToSkillField(*req.GrammarCategory)
		if err := s.userRepo.UpdateSkillScore(ctx, conv.UserID, skillField, -2); err != nil {
			slog.ErrorContext(ctx, "failed to update skill score after correction",
				slog.String("user_id", conv.UserID),
				slog.String("skill_field", skillField),
				slog.String("error", err.Error()),
			)
		}
	}

	slog.InfoContext(ctx, "correction created",
		slog.String("correction_id", created.ID),
		slog.String("conversation_id", conversationID),
		slog.String("message_id", req.MessageID),
		slog.String("severity", string(req.Severity)),
	)

	return created, nil
}

// grammarCategoryToSkillField maps a grammar category to the corresponding user profile
// skill score field name. Grammar-related categories map to "grammar_score", vocabulary-related
// categories map to "vocabulary_score", and everything else maps to "fluency_score".
func grammarCategoryToSkillField(category domain.GrammarCategory) string {
	switch category {
	case domain.GrammarCategoryWordOrder,
		domain.GrammarCategoryArticles,
		domain.GrammarCategoryKonjunktivII,
		domain.GrammarCategoryGenitive:
		return "grammar_score"
	case "verb_conjugation", "case_usage", "adjective_declension",
		"modal_verbs", "separable_verbs", "konjunktiv",
		"passive_voice", "relative_clauses":
		return "grammar_score"
	case domain.GrammarCategoryPrepositions, "vocabulary", "false_friends":
		return "vocabulary_score"
	default:
		return "fluency_score"
	}
}

// ListConversationCorrections retrieves all corrections for the given conversation.
// Returns a domain.NotFoundError if the conversation does not exist.
// Returns a domain.AuthorizationError if the ownerID does not match the conversation's user.
func (s *CorrectionService) ListConversationCorrections(ctx context.Context, conversationID, ownerID string) ([]*domain.Correction, error) {
	// Verify conversation exists and check ownership.
	conv, err := s.convRepo.GetByID(ctx, conversationID)
	if err != nil {
		return nil, err
	}

	if conv.UserID != ownerID {
		return nil, &domain.AuthorizationError{Message: "access denied"}
	}

	corrections, err := s.correctionRepo.ListByConversationID(ctx, conversationID)
	if err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "corrections listed",
		slog.String("conversation_id", conversationID),
		slog.Int("count", len(corrections)),
	)

	return corrections, nil
}
