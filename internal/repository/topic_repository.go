package repository

import (
	"context"

	"github.com/evtim/sprachfreund-api/internal/domain"
)

// TopicFilter holds optional filter parameters for listing topics.
type TopicFilter struct {
	Category   *domain.TopicCategory
	Difficulty *domain.TopicDifficulty
	IsActive   *bool
	Limit      int
	Offset     int
}

// TopicRepository defines the data access interface for topic operations.
type TopicRepository interface {
	// List retrieves a paginated, filtered list of topics and the total count.
	List(ctx context.Context, filter TopicFilter) ([]*domain.Topic, int, error)
	// GetByID retrieves a topic by its unique identifier.
	GetByID(ctx context.Context, id string) (*domain.Topic, error)
	// Create persists a new topic and returns it with generated fields populated.
	Create(ctx context.Context, topic *domain.Topic) (*domain.Topic, error)
	// Update persists changes to an existing topic.
	Update(ctx context.Context, topic *domain.Topic) (*domain.Topic, error)
	// Deactivate soft-deletes a topic by setting is_active to false.
	Deactivate(ctx context.Context, id string) error
}
