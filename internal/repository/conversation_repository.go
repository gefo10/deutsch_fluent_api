package repository

import (
	"context"

	"github.com/evtim/sprachfreund-api/internal/domain"
)

// ConversationFilter holds optional filter parameters for listing conversations.
type ConversationFilter struct {
	Status *domain.ConversationStatus
	Limit  int
	Offset int
}

// ConversationRepository defines the data access interface for conversation operations.
type ConversationRepository interface {
	// Create persists a new conversation and returns it with generated fields populated.
	Create(ctx context.Context, conv *domain.Conversation) (*domain.Conversation, error)
	// GetByID retrieves a conversation by its unique identifier.
	GetByID(ctx context.Context, id string) (*domain.Conversation, error)
	// GetByIDWithMessages retrieves a conversation and all its messages ordered by sequence number.
	GetByIDWithMessages(ctx context.Context, id string) (*domain.Conversation, []*domain.Message, error)
	// ListByUserID retrieves a paginated list of conversations for a user and the total count.
	ListByUserID(ctx context.Context, userID string, filter ConversationFilter) ([]*domain.Conversation, int, error)
	// Update persists changes to an existing conversation.
	Update(ctx context.Context, conv *domain.Conversation) (*domain.Conversation, error)
	// AddMessage persists a new message in a conversation.
	AddMessage(ctx context.Context, msg *domain.Message) (*domain.Message, error)
	// GetNextSequenceNumber returns the next available sequence number for a conversation.
	GetNextSequenceNumber(ctx context.Context, conversationID string) (int, error)
}
