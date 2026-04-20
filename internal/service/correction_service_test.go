package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/evtim/sprachfreund-api/internal/domain"
	"github.com/evtim/sprachfreund-api/internal/repository"
)

// mockCorrectionRepo is a test double implementing repository.CorrectionRepository.
type mockCorrectionRepo struct {
	createFn               func(ctx context.Context, correction *domain.Correction) (*domain.Correction, error)
	listByConversationIDFn func(ctx context.Context, conversationID string) ([]*domain.Correction, error)
}

func (m *mockCorrectionRepo) Create(ctx context.Context, correction *domain.Correction) (*domain.Correction, error) {
	return m.createFn(ctx, correction)
}
func (m *mockCorrectionRepo) ListByConversationID(ctx context.Context, conversationID string) ([]*domain.Correction, error) {
	return m.listByConversationIDFn(ctx, conversationID)
}

// mockConvRepoForCorrections is a minimal mock for conversation repo used in correction tests.
type mockConvRepoForCorrections struct {
	getByIDFn func(ctx context.Context, id string) (*domain.Conversation, error)
}

func (m *mockConvRepoForCorrections) Create(_ context.Context, c *domain.Conversation) (*domain.Conversation, error) {
	return c, nil
}
func (m *mockConvRepoForCorrections) GetByID(ctx context.Context, id string) (*domain.Conversation, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockConvRepoForCorrections) GetByIDWithMessages(_ context.Context, _ string) (*domain.Conversation, []*domain.Message, error) {
	return nil, nil, nil
}
func (m *mockConvRepoForCorrections) ListByUserID(_ context.Context, _ string, _ repository.ConversationFilter) ([]*domain.Conversation, int, error) {
	return nil, 0, nil
}
func (m *mockConvRepoForCorrections) Update(_ context.Context, c *domain.Conversation) (*domain.Conversation, error) {
	return c, nil
}
func (m *mockConvRepoForCorrections) AddMessage(_ context.Context, msg *domain.Message) (*domain.Message, error) {
	return msg, nil
}
func (m *mockConvRepoForCorrections) GetNextSequenceNumber(_ context.Context, _ string) (int, error) {
	return 1, nil
}

func TestCorrectionService_CreateCorrection(t *testing.T) {
	activeConv := &domain.Conversation{
		ID:     "conv-1",
		UserID: "user-1",
		Status: domain.ConversationStatusActive,
	}
	gramCat := domain.GrammarCategoryPrepositions

	tests := []struct {
		name    string
		convID  string
		ownerID string
		req     CreateCorrectionRequest
		conv    *domain.Conversation
		convErr error
		wantErr string
	}{
		{
			name:    "valid correction created",
			convID:  "conv-1",
			ownerID: "user-1",
			req: CreateCorrectionRequest{
				MessageID:       "msg-1",
				OriginalText:    "Ich habe das Buch auf dem Tisch gelegt.",
				CorrectedText:   "Ich habe das Buch auf den Tisch gelegt.",
				ExplanationDE:   "Akkusativ nach Bewegungsrichtung",
				ExplanationEN:   "Accusative for directional movement",
				Severity:        domain.CorrectionSeverityMajor,
				GrammarCategory: &gramCat,
			},
			conv: activeConv,
		},
		{
			name:    "non-existent conversation returns not found",
			convID:  "missing",
			ownerID: "user-1",
			req:     CreateCorrectionRequest{MessageID: "msg-1", OriginalText: "a", CorrectedText: "b", ExplanationDE: "c", ExplanationEN: "d", Severity: domain.CorrectionSeverityMinor},
			convErr: &domain.NotFoundError{Resource: "conversation", ID: "missing"},
			wantErr: "not found",
		},
		{
			name:    "empty message_id returns validation error",
			convID:  "conv-1",
			ownerID: "user-1",
			req: CreateCorrectionRequest{
				MessageID:     "",
				OriginalText:  "a",
				CorrectedText: "b",
				ExplanationDE: "c",
				ExplanationEN: "d",
				Severity:      domain.CorrectionSeverityMinor,
			},
			conv:    activeConv,
			wantErr: "message_id",
		},
		{
			name:    "empty original_text returns validation error",
			convID:  "conv-1",
			ownerID: "user-1",
			req: CreateCorrectionRequest{
				MessageID:     "msg-1",
				OriginalText:  "",
				CorrectedText: "b",
				ExplanationDE: "c",
				ExplanationEN: "d",
				Severity:      domain.CorrectionSeverityMinor,
			},
			conv:    activeConv,
			wantErr: "original_text",
		},
		{
			name:    "invalid severity returns validation error",
			convID:  "conv-1",
			ownerID: "user-1",
			req: CreateCorrectionRequest{
				MessageID:     "msg-1",
				OriginalText:  "a",
				CorrectedText: "b",
				ExplanationDE: "c",
				ExplanationEN: "d",
				Severity:      domain.CorrectionSeverity("extreme"),
			},
			conv:    activeConv,
			wantErr: "severity",
		},
		{
			name:    "wrong owner returns authorization error",
			convID:  "conv-1",
			ownerID: "user-999",
			req: CreateCorrectionRequest{
				MessageID:     "msg-1",
				OriginalText:  "a",
				CorrectedText: "b",
				ExplanationDE: "c",
				ExplanationEN: "d",
				Severity:      domain.CorrectionSeverityMinor,
			},
			conv:    activeConv,
			wantErr: "access denied",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			convRepo := &mockConvRepoForCorrections{
				getByIDFn: func(_ context.Context, id string) (*domain.Conversation, error) {
					if tt.convErr != nil {
						return nil, tt.convErr
					}
					return tt.conv, nil
				},
			}
			corrRepo := &mockCorrectionRepo{
				createFn: func(_ context.Context, c *domain.Correction) (*domain.Correction, error) {
					return c, nil
				},
			}
			userRepo := &mockUserRepoForConv{
				getByIDFn: func(_ context.Context, id string) (*domain.User, error) {
					return &domain.User{ID: id}, nil
				},
			}
			svc := NewCorrectionService(corrRepo, convRepo, userRepo, testLogger())

			result, err := svc.CreateCorrection(context.Background(), tt.convID, tt.ownerID, tt.req)

			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Nil(t, result)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.convID, result.ConversationID)
				assert.Equal(t, tt.req.MessageID, result.MessageID)
				assert.Equal(t, tt.req.Severity, result.Severity)
				assert.Equal(t, activeConv.UserID, result.UserID)
			}
		})
	}
}

func TestCorrectionService_ListConversationCorrections(t *testing.T) {
	tests := []struct {
		name    string
		convID  string
		ownerID string
		convErr error
		corrs   []*domain.Correction
		wantErr bool
	}{
		{
			name:    "returns corrections for existing conversation",
			convID:  "conv-1",
			ownerID: "user-1",
			corrs: []*domain.Correction{
				{ID: "corr-1", ConversationID: "conv-1"},
			},
		},
		{
			name:    "returns empty list when no corrections",
			convID:  "conv-1",
			ownerID: "user-1",
			corrs:   []*domain.Correction{},
		},
		{
			name:    "non-existent conversation returns not found",
			convID:  "missing",
			ownerID: "user-1",
			convErr: &domain.NotFoundError{Resource: "conversation", ID: "missing"},
			wantErr: true,
		},
		{
			name:    "wrong owner returns authorization error",
			convID:  "conv-1",
			ownerID: "user-999",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			convRepo := &mockConvRepoForCorrections{
				getByIDFn: func(_ context.Context, _ string) (*domain.Conversation, error) {
					if tt.convErr != nil {
						return nil, tt.convErr
					}
					return &domain.Conversation{ID: tt.convID, UserID: "user-1"}, nil
				},
			}
			corrRepo := &mockCorrectionRepo{
				listByConversationIDFn: func(_ context.Context, _ string) ([]*domain.Correction, error) {
					return tt.corrs, nil
				},
			}
			userRepo := &mockUserRepoForConv{
				getByIDFn: func(_ context.Context, id string) (*domain.User, error) {
					return &domain.User{ID: id}, nil
				},
			}
			svc := NewCorrectionService(corrRepo, convRepo, userRepo, testLogger())

			result, err := svc.ListConversationCorrections(context.Background(), tt.convID, tt.ownerID)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, len(tt.corrs), len(result))
			}
		})
	}
}
