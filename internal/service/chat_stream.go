package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/evtim/sprachfreund-api/internal/domain"
	"github.com/evtim/sprachfreund-api/internal/tutor"
)

// StreamEventEmitter delivers a named streaming event with a JSON-serializable
// payload to a transport (typically SSE). Implementations may return an error
// to signal client disconnect, which causes the service to abandon further emits
// while still finalizing persistence best-effort.
type StreamEventEmitter func(event string, payload any) error

// StreamStartPayload is sent once at the beginning of the stream after the user
// message has been persisted so the client can correlate.
type StreamStartPayload struct {
	ConversationID string `json:"conversation_id"`
	UserMessageID  string `json:"user_message_id"`
}

// StreamDeltaPayload is sent for each text chunk from the LLM.
type StreamDeltaPayload struct {
	Content string `json:"content"`
}

// StreamMessagePayload is sent once the assistant message has been persisted.
type StreamMessagePayload struct {
	Message *domain.Message `json:"message"`
}

// StreamCorrectionPayload is sent once per extracted correction after the
// assistant message lands.
type StreamCorrectionPayload struct {
	Correction *domain.Correction `json:"correction"`
}

// StreamDonePayload is the final event with token usage totals.
type StreamDonePayload struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// StreamErrorPayload is sent if the pipeline fails mid-stream. The transport
// should close the connection after writing it.
type StreamErrorPayload struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// ChatStream runs the same pipeline as Chat but streams the assistant reply
// token-by-token through emit. Events emitted, in order:
//
//	start        once, after user message persisted
//	delta        N times, one per LLM text chunk
//	message      once, after assistant message persisted
//	correction   once per extracted correction (zero or more)
//	done         once, terminal event
//
// On client disconnect (emit returns an error), the pipeline finalizes the
// partial assistant message to keep persistence and analytics honest, then
// returns the disconnect error so the handler can drop the connection.
func (s *TutorService) ChatStream(ctx context.Context, req ChatRequest, emit StreamEventEmitter) error {
	if req.Content == "" {
		return &domain.ValidationError{Field: "content", Message: "must not be empty"}
	}

	conv, msgs, err := s.convRepo.GetByIDWithMessages(ctx, req.ConversationID)
	if err != nil {
		return fmt.Errorf("loading conversation: %w", err)
	}

	if conv.Status != domain.ConversationStatusActive {
		return &domain.ValidationError{Field: "conversation_id", Message: "conversation is not active"}
	}

	profile, err := s.userRepo.GetProfile(ctx, req.UserID)
	if err != nil {
		var nfe *domain.NotFoundError
		if !errors.As(err, &nfe) {
			return fmt.Errorf("loading user profile: %w", err)
		}
		profile = nil
	}

	var topic *domain.Topic
	if conv.TopicID != nil && *conv.TopicID != "" {
		topic, err = s.topicRepo.GetByID(ctx, *conv.TopicID)
		if err != nil {
			var nfe *domain.NotFoundError
			if !errors.As(err, &nfe) {
				s.logger.ErrorContext(ctx, "failed to load topic for stream",
					slog.String("conversation_id", req.ConversationID),
					slog.String("error", err.Error()),
				)
			}
			topic = nil
		}
	}

	history := make([]domain.Message, 0, len(msgs))
	for _, m := range msgs {
		history = append(history, *m)
	}

	// Persist user message first so it has a sequence number and ID before
	// the stream begins (the start event references the ID).
	userSeq, err := s.convRepo.GetNextSequenceNumber(ctx, req.ConversationID)
	if err != nil {
		return fmt.Errorf("getting next sequence number: %w", err)
	}
	userMsg := &domain.Message{
		ID:             uuid.New().String(),
		ConversationID: req.ConversationID,
		Role:           domain.MessageRoleUser,
		Content:        req.Content,
		SequenceNumber: userSeq,
	}
	persistedUser, err := s.convRepo.AddMessage(ctx, userMsg)
	if err != nil {
		return fmt.Errorf("persisting user message: %w", err)
	}

	if err := emit("start", StreamStartPayload{
		ConversationID: req.ConversationID,
		UserMessageID:  persistedUser.ID,
	}); err != nil {
		return err
	}

	// Stream the assistant reply. The emit closure forwards each delta to the
	// transport. Returning a non-nil error from emit aborts streaming.
	var emitErr error
	tutorResp, streamErr := s.tutorClient.StreamMessage(ctx, tutor.TutorRequest{
		UserProfile:         profile,
		Topic:               topic,
		ConversationHistory: history,
		NewUserMessage:      req.Content,
	}, func(delta tutor.StreamDelta) error {
		if delta.Content == "" {
			return nil
		}
		if err := emit("delta", StreamDeltaPayload{Content: delta.Content}); err != nil {
			emitErr = err
			return err
		}
		return nil
	})

	// If emit failed mid-stream, the client is gone — persist whatever we have
	// and bail without further events.
	if emitErr != nil {
		s.persistAssistantPartial(ctx, req.ConversationID, tutorResp)
		return emitErr
	}

	if streamErr != nil {
		s.logger.ErrorContext(ctx, "tutor stream failed",
			slog.String("conversation_id", req.ConversationID),
			slog.String("error", streamErr.Error()),
		)
		_ = emit("error", StreamErrorPayload{
			Error:   "tutor_unavailable",
			Message: "the tutor service failed mid-response",
		})
		return fmt.Errorf("tutor stream: %w", streamErr)
	}

	// Persist the full assistant message.
	assistantSeq, err := s.convRepo.GetNextSequenceNumber(ctx, req.ConversationID)
	if err != nil {
		return fmt.Errorf("getting next sequence number: %w", err)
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
		return fmt.Errorf("persisting assistant message: %w", err)
	}

	if err := emit("message", StreamMessagePayload{Message: persistedAssistant}); err != nil {
		return err
	}

	s.logger.InfoContext(ctx, "chat stream turn completed",
		slog.String("conversation_id", req.ConversationID),
		slog.String("user_id", req.UserID),
		slog.Int("input_tokens", tutorResp.InputTokens),
		slog.Int("output_tokens", tutorResp.OutputTokens),
	)

	// Streak update — best-effort, mirror Chat behavior.
	if s.convService != nil {
		if err := s.convService.UpdateStreak(ctx, req.UserID); err != nil {
			s.logger.ErrorContext(ctx, "failed to update streak during chat stream",
				slog.String("user_id", req.UserID),
				slog.String("error", err.Error()),
			)
		}
	}

	// Extract corrections post-stream. Non-fatal if it fails.
	extracted, err := s.tutorClient.ExtractCorrections(ctx, req.Content, history)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to extract corrections during stream",
			slog.String("conversation_id", req.ConversationID),
			slog.String("error", err.Error()),
		)
	} else {
		for _, ec := range extracted {
			correction := &domain.Correction{
				ID:              uuid.New().String(),
				MessageID:       persistedUser.ID,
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
				s.logger.ErrorContext(ctx, "failed to persist correction during stream",
					slog.String("conversation_id", req.ConversationID),
					slog.String("error", err.Error()),
				)
				continue
			}
			if err := emit("correction", StreamCorrectionPayload{Correction: persisted}); err != nil {
				return err
			}
		}
	}

	if err := emit("done", StreamDonePayload{
		InputTokens:  tutorResp.InputTokens,
		OutputTokens: tutorResp.OutputTokens,
	}); err != nil {
		return err
	}

	return nil
}

// persistAssistantPartial saves whatever content was streamed before the
// client disconnected. Errors are logged but not propagated — the caller is
// already returning a disconnect error.
func (s *TutorService) persistAssistantPartial(ctx context.Context, conversationID string, partial tutor.TutorResponse) {
	if partial.Content == "" {
		return
	}
	// The request context may be cancelled (client gone). Use a detached
	// context with the same logger so the write still succeeds.
	bgCtx := context.WithoutCancel(ctx)

	seq, err := s.convRepo.GetNextSequenceNumber(bgCtx, conversationID)
	if err != nil {
		s.logger.ErrorContext(bgCtx, "failed to get sequence for partial assistant message",
			slog.String("conversation_id", conversationID),
			slog.String("error", err.Error()),
		)
		return
	}
	totalTokens := partial.InputTokens + partial.OutputTokens
	msg := &domain.Message{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		Role:           domain.MessageRoleAssistant,
		Content:        partial.Content,
		TokenCount:     &totalTokens,
		SequenceNumber: seq,
	}
	if _, err := s.convRepo.AddMessage(bgCtx, msg); err != nil {
		s.logger.ErrorContext(bgCtx, "failed to persist partial assistant message",
			slog.String("conversation_id", conversationID),
			slog.String("error", err.Error()),
		)
	}
}
