package service

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"github.com/evtim/sprachfreund-api/internal/domain"
	"github.com/evtim/sprachfreund-api/internal/repository"
)

// CreateTopicRequest holds the input data for creating a new topic.
type CreateTopicRequest struct {
	Title          string
	Description    string
	Category       domain.TopicCategory
	Difficulty     domain.TopicDifficulty
	ExamplePrompts []string
}

// UpdateTopicRequest holds the optional input data for updating an existing topic.
type UpdateTopicRequest struct {
	Title          *string
	Description    *string
	Category       *domain.TopicCategory
	Difficulty     *domain.TopicDifficulty
	ExamplePrompts []string
	IsActive       *bool
}

// TopicService provides business logic for topic management.
type TopicService struct {
	topicRepo repository.TopicRepository
	logger    *slog.Logger
}

// NewTopicService creates a new TopicService with the given repository and logger.
func NewTopicService(topicRepo repository.TopicRepository, logger *slog.Logger) *TopicService {
	return &TopicService{
		topicRepo: topicRepo,
		logger:    logger,
	}
}

// ListTopics retrieves a paginated, filtered list of topics.
func (s *TopicService) ListTopics(ctx context.Context, filter repository.TopicFilter) ([]*domain.Topic, int, error) {
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	topics, total, err := s.topicRepo.List(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	slog.InfoContext(ctx, "topics listed",
		slog.Int("count", len(topics)),
		slog.Int("total", total),
	)

	return topics, total, nil
}

// GetTopic retrieves a topic by its unique identifier.
// Returns a domain.NotFoundError if the topic does not exist.
func (s *TopicService) GetTopic(ctx context.Context, id string) (*domain.Topic, error) {
	topic, err := s.topicRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "topic retrieved",
		slog.String("topic_id", topic.ID),
	)

	return topic, nil
}

// CreateTopic validates and persists a new topic.
// Returns a domain.ValidationError if required fields are missing or invalid.
func (s *TopicService) CreateTopic(ctx context.Context, req CreateTopicRequest) (*domain.Topic, error) {
	if req.Title == "" {
		return nil, &domain.ValidationError{Field: "title", Message: "must not be empty"}
	}
	if req.Description == "" {
		return nil, &domain.ValidationError{Field: "description", Message: "must not be empty"}
	}
	if !domain.ValidTopicCategories[req.Category] {
		return nil, &domain.ValidationError{Field: "category", Message: "must be a valid category"}
	}
	if !domain.ValidTopicDifficulties[req.Difficulty] {
		return nil, &domain.ValidationError{Field: "difficulty", Message: "must be a valid difficulty"}
	}
	if len(req.ExamplePrompts) == 0 {
		return nil, &domain.ValidationError{Field: "example_prompts", Message: "must have at least one prompt"}
	}

	topic := &domain.Topic{
		ID:             uuid.New().String(),
		Title:          req.Title,
		Description:    req.Description,
		Category:       req.Category,
		Difficulty:     req.Difficulty,
		ExamplePrompts: req.ExamplePrompts,
		IsActive:       true,
	}

	created, err := s.topicRepo.Create(ctx, topic)
	if err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "topic created",
		slog.String("topic_id", created.ID),
		slog.String("category", string(created.Category)),
		slog.String("difficulty", string(created.Difficulty)),
	)

	return created, nil
}

// UpdateTopic applies partial updates to an existing topic.
// Returns a domain.NotFoundError if the topic does not exist.
func (s *TopicService) UpdateTopic(ctx context.Context, id string, req UpdateTopicRequest) (*domain.Topic, error) {
	topic, err := s.topicRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		if *req.Title == "" {
			return nil, &domain.ValidationError{Field: "title", Message: "must not be empty"}
		}
		topic.Title = *req.Title
	}
	if req.Description != nil {
		if *req.Description == "" {
			return nil, &domain.ValidationError{Field: "description", Message: "must not be empty"}
		}
		topic.Description = *req.Description
	}
	if req.Category != nil {
		if !domain.ValidTopicCategories[*req.Category] {
			return nil, &domain.ValidationError{Field: "category", Message: "must be a valid category"}
		}
		topic.Category = *req.Category
	}
	if req.Difficulty != nil {
		if !domain.ValidTopicDifficulties[*req.Difficulty] {
			return nil, &domain.ValidationError{Field: "difficulty", Message: "must be a valid difficulty"}
		}
		topic.Difficulty = *req.Difficulty
	}
	if req.ExamplePrompts != nil {
		if len(req.ExamplePrompts) == 0 {
			return nil, &domain.ValidationError{Field: "example_prompts", Message: "must have at least one prompt"}
		}
		topic.ExamplePrompts = req.ExamplePrompts
	}
	if req.IsActive != nil {
		topic.IsActive = *req.IsActive
	}

	updated, err := s.topicRepo.Update(ctx, topic)
	if err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "topic updated",
		slog.String("topic_id", updated.ID),
	)

	return updated, nil
}

// DeactivateTopic soft-deletes a topic by setting is_active to false.
// Returns a domain.NotFoundError if the topic does not exist.
func (s *TopicService) DeactivateTopic(ctx context.Context, id string) error {
	if err := s.topicRepo.Deactivate(ctx, id); err != nil {
		return err
	}

	slog.InfoContext(ctx, "topic deactivated",
		slog.String("topic_id", id),
	)

	return nil
}
