package service

import (
	"context"
	"log/slog"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/evtim/sprachfreund-api/internal/domain"
	"github.com/evtim/sprachfreund-api/internal/repository"
)

// mockTopicRepo is a test double implementing repository.TopicRepository.
type mockTopicRepo struct {
	listFn       func(ctx context.Context, filter repository.TopicFilter) ([]*domain.Topic, int, error)
	getByIDFn    func(ctx context.Context, id string) (*domain.Topic, error)
	createFn     func(ctx context.Context, topic *domain.Topic) (*domain.Topic, error)
	updateFn     func(ctx context.Context, topic *domain.Topic) (*domain.Topic, error)
	deactivateFn func(ctx context.Context, id string) error
}

func (m *mockTopicRepo) List(ctx context.Context, filter repository.TopicFilter) ([]*domain.Topic, int, error) {
	return m.listFn(ctx, filter)
}
func (m *mockTopicRepo) GetByID(ctx context.Context, id string) (*domain.Topic, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockTopicRepo) Create(ctx context.Context, topic *domain.Topic) (*domain.Topic, error) {
	return m.createFn(ctx, topic)
}
func (m *mockTopicRepo) Update(ctx context.Context, topic *domain.Topic) (*domain.Topic, error) {
	return m.updateFn(ctx, topic)
}
func (m *mockTopicRepo) Deactivate(ctx context.Context, id string) error {
	return m.deactivateFn(ctx, id)
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestTopicService_CreateTopic(t *testing.T) {
	tests := []struct {
		name    string
		req     CreateTopicRequest
		wantErr string
	}{
		{
			name: "valid request creates topic",
			req: CreateTopicRequest{
				Title:          "Debating Politics",
				Description:    "Practice discussing German political topics",
				Category:       domain.TopicCategoryPolitics,
				Difficulty:     domain.TopicDifficultyC1,
				ExamplePrompts: []string{"Was halten Sie davon?"},
			},
		},
		{
			name: "empty title returns validation error",
			req: CreateTopicRequest{
				Title:          "",
				Description:    "Some description",
				Category:       domain.TopicCategoryPolitics,
				Difficulty:     domain.TopicDifficultyC1,
				ExamplePrompts: []string{"prompt"},
			},
			wantErr: "title",
		},
		{
			name: "empty description returns validation error",
			req: CreateTopicRequest{
				Title:          "Title",
				Description:    "",
				Category:       domain.TopicCategoryPolitics,
				Difficulty:     domain.TopicDifficultyC1,
				ExamplePrompts: []string{"prompt"},
			},
			wantErr: "description",
		},
		{
			name: "invalid category returns validation error",
			req: CreateTopicRequest{
				Title:          "Title",
				Description:    "Description",
				Category:       domain.TopicCategory("invalid"),
				Difficulty:     domain.TopicDifficultyC1,
				ExamplePrompts: []string{"prompt"},
			},
			wantErr: "category",
		},
		{
			name: "invalid difficulty returns validation error",
			req: CreateTopicRequest{
				Title:          "Title",
				Description:    "Description",
				Category:       domain.TopicCategoryPolitics,
				Difficulty:     domain.TopicDifficulty("a1"),
				ExamplePrompts: []string{"prompt"},
			},
			wantErr: "difficulty",
		},
		{
			name: "empty prompts returns validation error",
			req: CreateTopicRequest{
				Title:       "Title",
				Description: "Description",
				Category:    domain.TopicCategoryPolitics,
				Difficulty:  domain.TopicDifficultyC1,
			},
			wantErr: "example_prompts",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockTopicRepo{
				createFn: func(_ context.Context, topic *domain.Topic) (*domain.Topic, error) {
					return topic, nil
				},
			}
			svc := NewTopicService(repo, testLogger())

			result, err := svc.CreateTopic(context.Background(), tt.req)

			if tt.wantErr != "" {
				require.Error(t, err)
				var ve *domain.ValidationError
				require.ErrorAs(t, err, &ve)
				assert.Equal(t, tt.wantErr, ve.Field)
				assert.Nil(t, result)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.req.Title, result.Title)
				assert.Equal(t, tt.req.Category, result.Category)
				assert.True(t, result.IsActive)
			}
		})
	}
}

func TestTopicService_UpdateTopic(t *testing.T) {
	existingTopic := &domain.Topic{
		ID:             "topic-1",
		Title:          "Original Title",
		Description:    "Original Description",
		Category:       domain.TopicCategoryPolitics,
		Difficulty:     domain.TopicDifficultyC1,
		ExamplePrompts: []string{"prompt"},
		IsActive:       true,
	}

	tests := []struct {
		name    string
		req     UpdateTopicRequest
		wantErr string
	}{
		{
			name: "update title only",
			req: UpdateTopicRequest{
				Title: strPtr("New Title"),
			},
		},
		{
			name: "empty title returns validation error",
			req: UpdateTopicRequest{
				Title: strPtr(""),
			},
			wantErr: "title",
		},
		{
			name: "invalid category returns validation error",
			req: UpdateTopicRequest{
				Category: catPtr(domain.TopicCategory("invalid")),
			},
			wantErr: "category",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockTopicRepo{
				getByIDFn: func(_ context.Context, id string) (*domain.Topic, error) {
					// Return a copy so mutations don't leak between tests.
					copy := *existingTopic
					return &copy, nil
				},
				updateFn: func(_ context.Context, topic *domain.Topic) (*domain.Topic, error) {
					return topic, nil
				},
			}
			svc := NewTopicService(repo, testLogger())

			result, err := svc.UpdateTopic(context.Background(), "topic-1", tt.req)

			if tt.wantErr != "" {
				require.Error(t, err)
				var ve *domain.ValidationError
				require.ErrorAs(t, err, &ve)
				assert.Equal(t, tt.wantErr, ve.Field)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, result)
			}
		})
	}
}

func TestTopicService_DeactivateTopic(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		err     error
		wantErr bool
	}{
		{
			name: "existing topic deactivated successfully",
			id:   "topic-1",
		},
		{
			name:    "non-existent topic returns not found",
			id:      "missing",
			err:     &domain.NotFoundError{Resource: "topic", ID: "missing"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockTopicRepo{
				deactivateFn: func(_ context.Context, id string) error {
					return tt.err
				},
			}
			svc := NewTopicService(repo, testLogger())

			err := svc.DeactivateTopic(context.Background(), tt.id)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func strPtr(s string) *string { return &s }
func catPtr(c domain.TopicCategory) *domain.TopicCategory { return &c }
