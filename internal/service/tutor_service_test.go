package service

import (
	"context"
	"os"
	"testing"

	"log/slog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/evtim/sprachfreund-api/internal/domain"
	"github.com/evtim/sprachfreund-api/internal/repository"
	"github.com/evtim/sprachfreund-api/internal/tutor"
)

// mockTutorClient implements TutorClient for testing.
type mockTutorClient struct {
	sendMessageFn        func(ctx context.Context, req tutor.TutorRequest) (tutor.TutorResponse, error)
	streamMessageFn      func(ctx context.Context, req tutor.TutorRequest, emit tutor.StreamEmitter) (tutor.TutorResponse, error)
	extractCorrectionsFn func(ctx context.Context, userMessage string, conversationContext []domain.Message) ([]tutor.ExtractedCorrection, error)
	generateSummaryFn    func(ctx context.Context, messages []domain.Message, corrections []*domain.Correction) (string, error)
}

func (m *mockTutorClient) SendMessage(ctx context.Context, req tutor.TutorRequest) (tutor.TutorResponse, error) {
	return m.sendMessageFn(ctx, req)
}

func (m *mockTutorClient) StreamMessage(ctx context.Context, req tutor.TutorRequest, emit tutor.StreamEmitter) (tutor.TutorResponse, error) {
	if m.streamMessageFn != nil {
		return m.streamMessageFn(ctx, req, emit)
	}
	// Default: fall through to sendMessageFn and emit the full content as a single chunk.
	resp, err := m.sendMessageFn(ctx, req)
	if err != nil {
		return resp, err
	}
	if emit != nil && resp.Content != "" {
		if emitErr := emit(tutor.StreamDelta{Content: resp.Content}); emitErr != nil {
			return resp, emitErr
		}
	}
	return resp, nil
}

func (m *mockTutorClient) ExtractCorrections(ctx context.Context, userMessage string, conversationContext []domain.Message) ([]tutor.ExtractedCorrection, error) {
	return m.extractCorrectionsFn(ctx, userMessage, conversationContext)
}

func (m *mockTutorClient) GenerateSummary(ctx context.Context, messages []domain.Message, corrections []*domain.Correction) (string, error) {
	if m.generateSummaryFn != nil {
		return m.generateSummaryFn(ctx, messages, corrections)
	}
	return "Test summary", nil
}

// mockTopicRepoForTutor is a minimal mock implementing repository.TopicRepository for tutor tests.
type mockTopicRepoForTutor struct {
	getByIDFn func(ctx context.Context, id string) (*domain.Topic, error)
}

func (m *mockTopicRepoForTutor) List(_ context.Context, _ repository.TopicFilter) ([]*domain.Topic, int, error) {
	return nil, 0, nil
}
func (m *mockTopicRepoForTutor) GetByID(ctx context.Context, id string) (*domain.Topic, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, &domain.NotFoundError{Resource: "topic", ID: id}
}
func (m *mockTopicRepoForTutor) Create(_ context.Context, t *domain.Topic) (*domain.Topic, error) {
	return t, nil
}
func (m *mockTopicRepoForTutor) Update(_ context.Context, t *domain.Topic) (*domain.Topic, error) {
	return t, nil
}
func (m *mockTopicRepoForTutor) Deactivate(_ context.Context, _ string) error {
	return nil
}

func tutorTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestTutorService_Chat(t *testing.T) {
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
		name              string
		req               ChatRequest
		conv              *domain.Conversation
		msgs              []*domain.Message
		convErr           error
		profileErr        error
		tutorResp         tutor.TutorResponse
		tutorErr          error
		corrections       []tutor.ExtractedCorrection
		correctionErr     error
		wantErr           bool
		wantErrContains   string
		wantCorrCount     int
		wantAssistantText string
	}{
		{
			name: "happy path with corrections",
			req:  ChatRequest{ConversationID: "conv-1", UserID: "user-1", Content: "Ich gehe in den Schule."},
			conv: activeConv,
			msgs: []*domain.Message{},
			tutorResp: tutor.TutorResponse{
				Content:      "Sehr gut! Erzaehl mir mehr.",
				InputTokens:  100,
				OutputTokens: 20,
			},
			corrections: []tutor.ExtractedCorrection{
				{
					OriginalText:  "in den Schule",
					CorrectedText: "in die Schule",
					ExplanationDE: "Schule ist feminin.",
					ExplanationEN: "Schule is feminine.",
					Severity:      domain.CorrectionSeverityCritical,
				},
			},
			wantCorrCount:     1,
			wantAssistantText: "Sehr gut! Erzaehl mir mehr.",
		},
		{
			name: "happy path without corrections",
			req:  ChatRequest{ConversationID: "conv-1", UserID: "user-1", Content: "Ich gehe in die Schule."},
			conv: activeConv,
			msgs: []*domain.Message{},
			tutorResp: tutor.TutorResponse{
				Content:      "Toll!",
				InputTokens:  50,
				OutputTokens: 10,
			},
			corrections:       nil,
			wantCorrCount:     0,
			wantAssistantText: "Toll!",
		},
		{
			name:            "empty content returns validation error",
			req:             ChatRequest{ConversationID: "conv-1", UserID: "user-1", Content: ""},
			wantErr:         true,
			wantErrContains: "content",
		},
		{
			name:            "conversation not found",
			req:             ChatRequest{ConversationID: "missing", UserID: "user-1", Content: "Hallo"},
			convErr:         &domain.NotFoundError{Resource: "conversation", ID: "missing"},
			wantErr:         true,
			wantErrContains: "not found",
		},
		{
			name:            "completed conversation",
			req:             ChatRequest{ConversationID: "conv-2", UserID: "user-1", Content: "Hallo"},
			conv:            completedConv,
			msgs:            []*domain.Message{},
			wantErr:         true,
			wantErrContains: "not active",
		},
		{
			name: "correction extraction failure still returns assistant message",
			req:  ChatRequest{ConversationID: "conv-1", UserID: "user-1", Content: "Hallo Welt"},
			conv: activeConv,
			msgs: []*domain.Message{},
			tutorResp: tutor.TutorResponse{
				Content:      "Hallo!",
				InputTokens:  30,
				OutputTokens: 5,
			},
			correctionErr:     assert.AnError,
			wantCorrCount:     0,
			wantAssistantText: "Hallo!",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seqCounter := 0
			convRepo := &mockConvRepo{
				getByIDFn: func(_ context.Context, id string) (*domain.Conversation, error) {
					if tt.convErr != nil {
						return nil, tt.convErr
					}
					return tt.conv, nil
				},
				getByIDWithMessagesFn: func(_ context.Context, id string) (*domain.Conversation, []*domain.Message, error) {
					if tt.convErr != nil {
						return nil, nil, tt.convErr
					}
					return tt.conv, tt.msgs, nil
				},
				getNextSeqFn: func(_ context.Context, _ string) (int, error) {
					seqCounter++
					return seqCounter, nil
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

			correctionRepo := &mockCorrectionRepo{
				createFn: func(_ context.Context, c *domain.Correction) (*domain.Correction, error) {
					return c, nil
				},
				listByConversationIDFn: func(_ context.Context, _ string) ([]*domain.Correction, error) {
					return nil, nil
				},
			}

			tutorClient := &mockTutorClient{
				sendMessageFn: func(_ context.Context, _ tutor.TutorRequest) (tutor.TutorResponse, error) {
					if tt.tutorErr != nil {
						return tutor.TutorResponse{}, tt.tutorErr
					}
					return tt.tutorResp, nil
				},
				extractCorrectionsFn: func(_ context.Context, _ string, _ []domain.Message) ([]tutor.ExtractedCorrection, error) {
					if tt.correctionErr != nil {
						return nil, tt.correctionErr
					}
					return tt.corrections, nil
				},
			}

			topicRepo := &mockTopicRepoForTutor{}
			convService := NewConversationService(convRepo, userRepo, tutorTestLogger())
			svc := NewTutorService(tutorClient, convRepo, correctionRepo, userRepo, topicRepo, convService, tutorTestLogger())

			resp, err := svc.Chat(context.Background(), tt.req)

			if tt.wantErr {
				require.Error(t, err)
				if tt.wantErrContains != "" {
					assert.Contains(t, err.Error(), tt.wantErrContains)
				}
				return
			}

			require.NoError(t, err)
			assert.NotNil(t, resp.AssistantMessage)
			assert.Equal(t, tt.wantAssistantText, resp.AssistantMessage.Content)
			assert.Equal(t, domain.MessageRoleAssistant, resp.AssistantMessage.Role)

			if tt.wantCorrCount > 0 {
				assert.Len(t, resp.Corrections, tt.wantCorrCount)
			} else {
				assert.Empty(t, resp.Corrections)
			}
		})
	}
}
