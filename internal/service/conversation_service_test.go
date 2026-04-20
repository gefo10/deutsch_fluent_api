package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/evtim/sprachfreund-api/internal/domain"
	"github.com/evtim/sprachfreund-api/internal/repository"
)

// mockConvRepo is a test double implementing repository.ConversationRepository.
type mockConvRepo struct {
	createFn               func(ctx context.Context, conv *domain.Conversation) (*domain.Conversation, error)
	getByIDFn              func(ctx context.Context, id string) (*domain.Conversation, error)
	getByIDWithMessagesFn  func(ctx context.Context, id string) (*domain.Conversation, []*domain.Message, error)
	listByUserIDFn         func(ctx context.Context, userID string, filter repository.ConversationFilter) ([]*domain.Conversation, int, error)
	updateFn               func(ctx context.Context, conv *domain.Conversation) (*domain.Conversation, error)
	addMessageFn           func(ctx context.Context, msg *domain.Message) (*domain.Message, error)
	getNextSeqFn           func(ctx context.Context, conversationID string) (int, error)
}

func (m *mockConvRepo) Create(ctx context.Context, conv *domain.Conversation) (*domain.Conversation, error) {
	return m.createFn(ctx, conv)
}
func (m *mockConvRepo) GetByID(ctx context.Context, id string) (*domain.Conversation, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockConvRepo) GetByIDWithMessages(ctx context.Context, id string) (*domain.Conversation, []*domain.Message, error) {
	return m.getByIDWithMessagesFn(ctx, id)
}
func (m *mockConvRepo) ListByUserID(ctx context.Context, userID string, filter repository.ConversationFilter) ([]*domain.Conversation, int, error) {
	return m.listByUserIDFn(ctx, userID, filter)
}
func (m *mockConvRepo) Update(ctx context.Context, conv *domain.Conversation) (*domain.Conversation, error) {
	return m.updateFn(ctx, conv)
}
func (m *mockConvRepo) AddMessage(ctx context.Context, msg *domain.Message) (*domain.Message, error) {
	return m.addMessageFn(ctx, msg)
}
func (m *mockConvRepo) GetNextSequenceNumber(ctx context.Context, conversationID string) (int, error) {
	return m.getNextSeqFn(ctx, conversationID)
}

// mockUserRepoForConv is a minimal mock implementing repository.UserRepository for conversation tests.
type mockUserRepoForConv struct {
	getByIDFn func(ctx context.Context, id string) (*domain.User, error)
}

func (m *mockUserRepoForConv) GetByID(ctx context.Context, id string) (*domain.User, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockUserRepoForConv) Create(_ context.Context, u *domain.User) (*domain.User, error) {
	return u, nil
}
func (m *mockUserRepoForConv) GetByEmail(_ context.Context, _ string) (*domain.User, error) {
	return nil, nil
}
func (m *mockUserRepoForConv) Update(_ context.Context, u *domain.User) (*domain.User, error) {
	return u, nil
}
func (m *mockUserRepoForConv) GetProfile(_ context.Context, _ string) (*domain.UserProfile, error) {
	return nil, &domain.NotFoundError{Resource: "user_profile", ID: ""}
}
func (m *mockUserRepoForConv) UpsertProfile(_ context.Context, p *domain.UserProfile) (*domain.UserProfile, error) {
	return p, nil
}
func (m *mockUserRepoForConv) GetStreak(_ context.Context, _ string) (*domain.UserStreak, error) {
	return nil, &domain.NotFoundError{Resource: "user_streak", ID: ""}
}
func (m *mockUserRepoForConv) UpsertStreak(_ context.Context, s *domain.UserStreak) (*domain.UserStreak, error) {
	return s, nil
}
func (m *mockUserRepoForConv) UpdateProfileScore(_ context.Context, _ string, _ int) error {
	return nil
}
func (m *mockUserRepoForConv) UpdateWeakSpots(_ context.Context, _ string, _ domain.GrammarCategory) error {
	return nil
}
func (m *mockUserRepoForConv) UpdateSkillScore(_ context.Context, _ string, _ string, _ int) error {
	return nil
}

func TestConversationService_StartConversation(t *testing.T) {
	topicID := "topic-1"

	tests := []struct {
		name       string
		userID     string
		topicID    *string
		userErr    error
		wantErr    bool
		wantErrMsg string
	}{
		{
			name:    "valid request starts conversation",
			userID:  "user-1",
			topicID: &topicID,
		},
		{
			name:   "nil topic ID is allowed",
			userID: "user-1",
		},
		{
			name:    "non-existent user returns not found",
			userID:  "missing",
			userErr: &domain.NotFoundError{Resource: "user", ID: "missing"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := &mockUserRepoForConv{
				getByIDFn: func(_ context.Context, id string) (*domain.User, error) {
					if tt.userErr != nil {
						return nil, tt.userErr
					}
					return &domain.User{ID: id}, nil
				},
			}
			convRepo := &mockConvRepo{
				createFn: func(_ context.Context, conv *domain.Conversation) (*domain.Conversation, error) {
					return conv, nil
				},
			}
			svc := NewConversationService(convRepo, userRepo, testLogger())

			result, err := svc.StartConversation(context.Background(), tt.userID, tt.topicID)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, result)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.userID, result.UserID)
				assert.Equal(t, domain.ConversationStatusActive, result.Status)
				if tt.topicID != nil {
					assert.Equal(t, tt.topicID, result.TopicID)
				}
			}
		})
	}
}

func TestConversationService_AddMessage(t *testing.T) {
	activeConv := &domain.Conversation{
		ID:     "conv-1",
		UserID: "user-1",
		Status: domain.ConversationStatusActive,
	}
	completedConv := &domain.Conversation{
		ID:     "conv-2",
		UserID: "user-1",
		Status: domain.ConversationStatusCompleted,
	}

	tests := []struct {
		name    string
		convID  string
		ownerID string
		role    string
		content string
		conv    *domain.Conversation
		convErr error
		wantErr string
	}{
		{
			name:    "valid user message added",
			convID:  "conv-1",
			ownerID: "user-1",
			role:    "user",
			content: "Hallo, wie geht es Ihnen?",
			conv:    activeConv,
		},
		{
			name:    "valid assistant message added",
			convID:  "conv-1",
			ownerID: "user-1",
			role:    "assistant",
			content: "Mir geht es gut, danke!",
			conv:    activeConv,
		},
		{
			name:    "non-existent conversation returns not found",
			convID:  "missing",
			ownerID: "user-1",
			role:    "user",
			content: "Hallo",
			convErr: &domain.NotFoundError{Resource: "conversation", ID: "missing"},
			wantErr: "not found",
		},
		{
			name:    "completed conversation returns validation error",
			convID:  "conv-2",
			ownerID: "user-1",
			role:    "user",
			content: "Hallo",
			conv:    completedConv,
			wantErr: "not active",
		},
		{
			name:    "invalid role returns validation error",
			convID:  "conv-1",
			ownerID: "user-1",
			role:    "system",
			content: "Hallo",
			conv:    activeConv,
			wantErr: "role",
		},
		{
			name:    "empty content returns validation error",
			convID:  "conv-1",
			ownerID: "user-1",
			role:    "user",
			content: "",
			conv:    activeConv,
			wantErr: "content",
		},
		{
			name:    "wrong owner returns authorization error",
			convID:  "conv-1",
			ownerID: "user-999",
			role:    "user",
			content: "Hallo",
			conv:    activeConv,
			wantErr: "access denied",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			convRepo := &mockConvRepo{
				getByIDFn: func(_ context.Context, id string) (*domain.Conversation, error) {
					if tt.convErr != nil {
						return nil, tt.convErr
					}
					return tt.conv, nil
				},
				getNextSeqFn: func(_ context.Context, _ string) (int, error) {
					return 1, nil
				},
				addMessageFn: func(_ context.Context, msg *domain.Message) (*domain.Message, error) {
					return msg, nil
				},
			}
			userRepo := &mockUserRepoForConv{
				getByIDFn: func(_ context.Context, id string) (*domain.User, error) {
					return &domain.User{ID: id}, nil
				},
			}
			svc := NewConversationService(convRepo, userRepo, testLogger())

			result, err := svc.AddMessage(context.Background(), tt.convID, tt.ownerID, tt.role, tt.content, nil)

			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Nil(t, result)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.convID, result.ConversationID)
				assert.Equal(t, domain.MessageRole(tt.role), result.Role)
				assert.Equal(t, tt.content, result.Content)
			}
		})
	}
}
