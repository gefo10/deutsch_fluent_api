package repository

import (
	"context"

	"github.com/evtim/sprachfreund-api/internal/domain"
)

// CorrectionRepository defines the data access interface for correction operations.
type CorrectionRepository interface {
	// Create persists a new correction and returns it with generated fields populated.
	Create(ctx context.Context, correction *domain.Correction) (*domain.Correction, error)
	// ListByConversationID retrieves all corrections for the given conversation.
	ListByConversationID(ctx context.Context, conversationID string) ([]*domain.Correction, error)
}
