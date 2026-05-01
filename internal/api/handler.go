// Package api provides the HTTP handler layer for the Sprachfreund API.
// Handlers are thin: they parse requests, delegate to the service layer,
// and marshal responses.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/evtim/sprachfreund-api/internal/domain"
	"github.com/evtim/sprachfreund-api/internal/middleware"
	"github.com/evtim/sprachfreund-api/internal/repository"
	"github.com/evtim/sprachfreund-api/internal/service"
)

// Handler implements the API endpoints for the Sprachfreund application.
type Handler struct {
	authService         *service.AuthService
	healthService       *service.HealthService
	userService         *service.UserService
	topicService        *service.TopicService
	conversationService *service.ConversationService
	correctionService   *service.CorrectionService
	tutorService        *service.TutorService
	logger              *slog.Logger
}

// NewHandler creates a new Handler with the given dependencies.
func NewHandler(
	authService *service.AuthService,
	healthService *service.HealthService,
	userService *service.UserService,
	topicService *service.TopicService,
	conversationService *service.ConversationService,
	correctionService *service.CorrectionService,
	tutorService *service.TutorService,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		authService:         authService,
		healthService:       healthService,
		userService:         userService,
		topicService:        topicService,
		conversationService: conversationService,
		correctionService:   correctionService,
		tutorService:        tutorService,
		logger:              logger,
	}
}

// Register handles POST /auth/register — creates a new user and returns a token pair.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email          string `json:"email"`
		DisplayName    string `json:"display_name"`
		NativeLanguage string `json:"native_language"`
		Password       string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, &domain.ValidationError{Field: "body", Message: "invalid JSON"})
		return
	}

	user, pair, err := h.authService.Register(r.Context(), service.RegisterRequest{
		Email:          req.Email,
		DisplayName:    req.DisplayName,
		NativeLanguage: req.NativeLanguage,
		Password:       req.Password,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"access_token":  pair.AccessToken,
		"refresh_token": pair.RefreshToken,
		"expires_in":    pair.ExpiresIn,
		"user":          user,
	})
}

// Login handles POST /auth/login — validates credentials and returns a token pair.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, &domain.ValidationError{Field: "body", Message: "invalid JSON"})
		return
	}

	user, pair, err := h.authService.Login(r.Context(), service.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"access_token":  pair.AccessToken,
		"refresh_token": pair.RefreshToken,
		"expires_in":    pair.ExpiresIn,
		"user":          user,
	})
}

// RefreshToken handles POST /auth/refresh — rotates a refresh token and returns a new token pair.
func (h *Handler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, &domain.ValidationError{Field: "body", Message: "invalid JSON"})
		return
	}
	if req.RefreshToken == "" {
		writeError(w, &domain.ValidationError{Field: "refresh_token", Message: "must not be empty"})
		return
	}

	pair, err := h.authService.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		var expired *domain.TokenExpiredError
		if errors.As(err, &expired) {
			writeJSON(w, http.StatusUnauthorized, errorResponse("unauthorized", err.Error()))
			return
		}
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, pair)
}

// Logout handles POST /auth/logout — revokes a refresh token.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, &domain.ValidationError{Field: "body", Message: "invalid JSON"})
		return
	}

	if req.RefreshToken != "" {
		_ = h.authService.Logout(r.Context(), req.RefreshToken)
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetMe handles GET /auth/me — returns the currently authenticated user from their JWT token.
func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	user, err := h.userService.GetUser(r.Context(), userID)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, user)
}

// GetHealth handles GET /healthz and returns the service health status.
func (h *Handler) GetHealth(w http.ResponseWriter, r *http.Request) {
	status := h.healthService.Check(r.Context())

	code := http.StatusOK
	if status.Status != "ok" {
		code = http.StatusServiceUnavailable
	}

	h.logger.InfoContext(r.Context(), "health check",
		slog.String("status", status.Status),
	)

	writeJSON(w, code, map[string]any{
		"status":    status.Status,
		"version":   status.Version,
		"timestamp": status.Timestamp,
	})
}

// RegisterUser handles POST /users and creates a new user account.
func (h *Handler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email          string `json:"email"`
		DisplayName    string `json:"display_name"`
		NativeLanguage string `json:"native_language"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, &domain.ValidationError{Field: "body", Message: "invalid JSON"})
		return
	}

	user, err := h.userService.RegisterUser(r.Context(), req.Email, req.DisplayName, req.NativeLanguage)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

// GetUser handles GET /users/{user_id}.
func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "user_id")

	user, err := h.userService.GetUser(r.Context(), userID)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, user)
}

// UpdateUser handles PUT /users/{user_id}.
func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "user_id")

	var req struct {
		DisplayName    *string `json:"display_name"`
		NativeLanguage *string `json:"native_language"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse("bad_request", "invalid JSON body"))
		return
	}

	user, err := h.userService.UpdateUser(r.Context(), userID, req.DisplayName, req.NativeLanguage)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, user)
}

// GetUserProfile handles GET /users/{user_id}/profile.
func (h *Handler) GetUserProfile(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "user_id")

	profile, streak, err := h.userService.GetProfile(r.Context(), userID)
	if err != nil {
		writeError(w, err)
		return
	}

	resp := map[string]any{
		"id":                  profile.ID,
		"user_id":             profile.UserID,
		"grammar_score":       profile.GrammarScore,
		"vocabulary_score":    profile.VocabularyScore,
		"fluency_score":       profile.FluencyScore,
		"weak_spots":          profile.WeakSpots,
		"preferences":         profile.Preferences,
		"total_conversations": profile.TotalConversations,
		"total_corrections":   profile.TotalCorrections,
		"current_streak":      streak.CurrentStreak,
		"longest_streak":      streak.LongestStreak,
		"last_activity_date":  streak.LastActivityDate,
		"created_at":          profile.CreatedAt,
		"updated_at":          profile.UpdatedAt,
	}

	writeJSON(w, http.StatusOK, resp)
}

// GetUserStats handles GET /users/{user_id}/stats.
func (h *Handler) GetUserStats(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "user_id")

	profile, _, err := h.userService.GetProfile(r.Context(), userID)
	if err != nil {
		writeError(w, err)
		return
	}

	resp := map[string]any{
		"total_conversations": profile.TotalConversations,
		"total_corrections":   profile.TotalCorrections,
		"grammar_score":       profile.GrammarScore,
		"vocabulary_score":    profile.VocabularyScore,
		"fluency_score":       profile.FluencyScore,
		"weak_spots":          profile.WeakSpots,
	}

	writeJSON(w, http.StatusOK, resp)
}

// ListTopics handles GET /topics.
func (h *Handler) ListTopics(w http.ResponseWriter, r *http.Request) {
	filter := repository.TopicFilter{
		Limit:  parseIntQuery(r, "limit", 20),
		Offset: parseIntQuery(r, "offset", 0),
	}

	if cat := r.URL.Query().Get("category"); cat != "" {
		c := domain.TopicCategory(cat)
		filter.Category = &c
	}
	if diff := r.URL.Query().Get("difficulty"); diff != "" {
		d := domain.TopicDifficulty(diff)
		filter.Difficulty = &d
	}
	if active := r.URL.Query().Get("is_active"); active != "" {
		b, err := strconv.ParseBool(active)
		if err == nil {
			filter.IsActive = &b
		}
	}

	topics, total, err := h.topicService.ListTopics(r.Context(), filter)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, listResponse(topics, total, filter.Limit, filter.Offset))
}

// CreateTopic handles POST /topics.
func (h *Handler) CreateTopic(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title          string                 `json:"title"`
		Description    string                 `json:"description"`
		Category       domain.TopicCategory   `json:"category"`
		Difficulty     domain.TopicDifficulty `json:"difficulty"`
		ExamplePrompts []string               `json:"example_prompts"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse("bad_request", "invalid JSON body"))
		return
	}

	topic, err := h.topicService.CreateTopic(r.Context(), service.CreateTopicRequest{
		Title:          req.Title,
		Description:    req.Description,
		Category:       req.Category,
		Difficulty:     req.Difficulty,
		ExamplePrompts: req.ExamplePrompts,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, topic)
}

// GetTopic handles GET /topics/{topic_id}.
func (h *Handler) GetTopic(w http.ResponseWriter, r *http.Request) {
	topicID := chi.URLParam(r, "topic_id")

	topic, err := h.topicService.GetTopic(r.Context(), topicID)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, topic)
}

// UpdateTopic handles PUT /topics/{topic_id}.
func (h *Handler) UpdateTopic(w http.ResponseWriter, r *http.Request) {
	topicID := chi.URLParam(r, "topic_id")

	var req struct {
		Title          *string                 `json:"title"`
		Description    *string                 `json:"description"`
		Category       *domain.TopicCategory   `json:"category"`
		Difficulty     *domain.TopicDifficulty `json:"difficulty"`
		ExamplePrompts []string                `json:"example_prompts"`
		IsActive       *bool                   `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse("bad_request", "invalid JSON body"))
		return
	}

	topic, err := h.topicService.UpdateTopic(r.Context(), topicID, service.UpdateTopicRequest{
		Title:          req.Title,
		Description:    req.Description,
		Category:       req.Category,
		Difficulty:     req.Difficulty,
		ExamplePrompts: req.ExamplePrompts,
		IsActive:       req.IsActive,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, topic)
}

// DeactivateTopic handles DELETE /topics/{topic_id}.
func (h *Handler) DeactivateTopic(w http.ResponseWriter, r *http.Request) {
	topicID := chi.URLParam(r, "topic_id")

	if err := h.topicService.DeactivateTopic(r.Context(), topicID); err != nil {
		writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// StartConversation handles POST /conversations.
func (h *Handler) StartConversation(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	var req struct {
		TopicID *string `json:"topic_id"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse("bad_request", "invalid JSON body"))
			return
		}
	}

	conv, err := h.conversationService.StartConversation(r.Context(), userID, req.TopicID)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, conv)
}

// GetConversation handles GET /conversations/{conversation_id}.
func (h *Handler) GetConversation(w http.ResponseWriter, r *http.Request) {
	convID := chi.URLParam(r, "conversation_id")

	ownerID := middleware.UserIDFromContext(r.Context())
	conv, msgs, err := h.conversationService.GetConversation(r.Context(), convID, ownerID)
	if err != nil {
		writeError(w, err)
		return
	}

	resp := map[string]any{
		"id":                conv.ID,
		"user_id":           conv.UserID,
		"topic_id":          conv.TopicID,
		"status":            conv.Status,
		"proficiency_score": conv.ProficiencyScore,
		"started_at":        conv.StartedAt,
		"ended_at":          conv.EndedAt,
		"created_at":        conv.CreatedAt,
		"updated_at":        conv.UpdatedAt,
		"messages":          msgs,
	}

	writeJSON(w, http.StatusOK, resp)
}

// AddMessage handles POST /conversations/{conversation_id}/messages.
func (h *Handler) AddMessage(w http.ResponseWriter, r *http.Request) {
	convID := chi.URLParam(r, "conversation_id")

	var req struct {
		Role       string `json:"role"`
		Content    string `json:"content"`
		TokenCount *int   `json:"token_count"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse("bad_request", "invalid JSON body"))
		return
	}

	ownerID := middleware.UserIDFromContext(r.Context())
	msg, err := h.conversationService.AddMessage(r.Context(), convID, ownerID, req.Role, req.Content, req.TokenCount)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, msg)
}

// CompleteConversation handles PUT /conversations/{conversation_id}/complete.
func (h *Handler) CompleteConversation(w http.ResponseWriter, r *http.Request) {
	convID := chi.URLParam(r, "conversation_id")

	var req struct {
		ProficiencyScore float64 `json:"proficiency_score"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse("bad_request", "invalid JSON body"))
		return
	}

	ownerID := middleware.UserIDFromContext(r.Context())
	conv, err := h.conversationService.CompleteConversation(r.Context(), convID, ownerID, req.ProficiencyScore)
	if err != nil {
		writeError(w, err)
		return
	}

	// Generate AI summary best-effort — don't fail the response if it errors.
	if h.tutorService != nil {
		summary, err := h.tutorService.GenerateConversationSummary(r.Context(), convID)
		if err != nil {
			slog.ErrorContext(r.Context(), "failed to generate conversation summary",
				slog.String("conversation_id", convID),
				slog.String("error", err.Error()),
			)
		} else {
			conv.Summary = &summary
		}
	}

	writeJSON(w, http.StatusOK, conv)
}

// GetConversationSummary handles GET /conversations/{conversation_id}/summary.
// Returns a cached summary if available, otherwise generates one via the AI tutor.
func (h *Handler) GetConversationSummary(w http.ResponseWriter, r *http.Request) {
	convID := chi.URLParam(r, "conversation_id")

	if h.tutorService == nil {
		writeJSON(w, http.StatusServiceUnavailable, errorResponse("service_unavailable", "AI tutor is not configured"))
		return
	}

	summary, err := h.tutorService.GenerateConversationSummary(r.Context(), convID)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"summary": summary,
	})
}

// ListUserConversations handles GET /users/{user_id}/conversations.
func (h *Handler) ListUserConversations(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "user_id")

	filter := repository.ConversationFilter{
		Limit:  parseIntQuery(r, "limit", 20),
		Offset: parseIntQuery(r, "offset", 0),
	}

	if status := r.URL.Query().Get("status"); status != "" {
		s := domain.ConversationStatus(status)
		filter.Status = &s
	}

	convs, total, err := h.conversationService.ListUserConversations(r.Context(), userID, filter)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, listResponse(convs, total, filter.Limit, filter.Offset))
}

// ListConversationCorrections handles GET /conversations/{conversation_id}/corrections.
func (h *Handler) ListConversationCorrections(w http.ResponseWriter, r *http.Request) {
	convID := chi.URLParam(r, "conversation_id")

	ownerID := middleware.UserIDFromContext(r.Context())
	corrections, err := h.correctionService.ListConversationCorrections(r.Context(), convID, ownerID)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, corrections)
}

// CreateCorrection handles POST /conversations/{conversation_id}/corrections.
func (h *Handler) CreateCorrection(w http.ResponseWriter, r *http.Request) {
	convID := chi.URLParam(r, "conversation_id")

	var req struct {
		MessageID       string                     `json:"message_id"`
		OriginalText    string                     `json:"original_text"`
		CorrectedText   string                     `json:"corrected_text"`
		ExplanationDE   string                     `json:"explanation_de"`
		ExplanationEN   string                     `json:"explanation_en"`
		Severity        domain.CorrectionSeverity  `json:"severity"`
		GrammarCategory *domain.GrammarCategory    `json:"grammar_category"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse("bad_request", "invalid JSON body"))
		return
	}

	ownerID := middleware.UserIDFromContext(r.Context())
	correction, err := h.correctionService.CreateCorrection(r.Context(), convID, ownerID, service.CreateCorrectionRequest{
		MessageID:       req.MessageID,
		OriginalText:    req.OriginalText,
		CorrectedText:   req.CorrectedText,
		ExplanationDE:   req.ExplanationDE,
		ExplanationEN:   req.ExplanationEN,
		Severity:        req.Severity,
		GrammarCategory: req.GrammarCategory,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, correction)
}

// ChatWithTutorStream handles POST /conversations/{conversation_id}/chat/stream.
// It streams the tutor's reply token-by-token over Server-Sent Events. After the
// reply lands, corrections are emitted as separate events so they don't break the
// reading flow. Event names: start, delta, message, correction, done, error.
func (h *Handler) ChatWithTutorStream(w http.ResponseWriter, r *http.Request) {
	convID := chi.URLParam(r, "conversation_id")
	userID := middleware.UserIDFromContext(r.Context())

	var req struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse("bad_request", "invalid JSON body"))
		return
	}
	if req.Content == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse("bad_request", "content is required"))
		return
	}

	if h.tutorService == nil {
		writeJSON(w, http.StatusServiceUnavailable, errorResponse("service_unavailable", "AI tutor is not configured"))
		return
	}

	sse, err := newSSEWriter(w)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse("internal_error", "streaming not supported"))
		return
	}

	emit := func(event string, payload any) error {
		// Bail early on client-cancelled contexts so we don't try to write to
		// a closed connection.
		if ctxErr := r.Context().Err(); ctxErr != nil {
			return ctxErr
		}
		return sse.writeEvent(event, payload)
	}

	err = h.tutorService.ChatStream(r.Context(), service.ChatRequest{
		ConversationID: convID,
		UserID:         userID,
		Content:        req.Content,
	}, emit)
	if err != nil {
		// If the client disconnected, the stream is already toast — log and return.
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			h.logger.InfoContext(r.Context(), "chat stream client disconnected",
				slog.String("conversation_id", convID),
				slog.String("user_id", userID),
			)
			return
		}
		// For server-side errors, emit a final error event if the stream is still open.
		var validation *domain.ValidationError
		var notFound *domain.NotFoundError
		switch {
		case errors.As(err, &validation):
			_ = sse.writeEvent("error", service.StreamErrorPayload{
				Error:   "validation_error",
				Message: err.Error(),
			})
		case errors.As(err, &notFound):
			_ = sse.writeEvent("error", service.StreamErrorPayload{
				Error:   "not_found",
				Message: err.Error(),
			})
		default:
			h.logger.ErrorContext(r.Context(), "chat stream failed",
				slog.String("conversation_id", convID),
				slog.String("error", err.Error()),
			)
			_ = sse.writeEvent("error", service.StreamErrorPayload{
				Error:   "internal_error",
				Message: "an unexpected error occurred",
			})
		}
	}
}

// ChatWithTutor handles POST /conversations/{conversation_id}/chat.
// It sends a user message to the AI tutor and returns the response along with any corrections.
func (h *Handler) ChatWithTutor(w http.ResponseWriter, r *http.Request) {
	convID := chi.URLParam(r, "conversation_id")
	userID := middleware.UserIDFromContext(r.Context())

	var req struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse("bad_request", "invalid JSON body"))
		return
	}

	if req.Content == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse("bad_request", "content is required"))
		return
	}

	if h.tutorService == nil {
		writeJSON(w, http.StatusServiceUnavailable, errorResponse("service_unavailable", "AI tutor is not configured"))
		return
	}

	resp, err := h.tutorService.Chat(r.Context(), service.ChatRequest{
		ConversationID: convID,
		UserID:         userID,
		Content:        req.Content,
	})
	if err != nil {
		var tutorErr *domain.TutorUnavailableError
		if errors.As(err, &tutorErr) {
			writeJSON(w, http.StatusServiceUnavailable, errorResponse("service_unavailable", err.Error()))
			return
		}
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// writeJSON serializes data as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(data)
}

// writeError maps domain errors to HTTP status codes and writes an error response.
func writeError(w http.ResponseWriter, err error) {
	var notFound *domain.NotFoundError
	var validation *domain.ValidationError
	var conflict *domain.ConflictError
	var authz *domain.AuthorizationError

	switch {
	case errors.As(err, &notFound):
		writeJSON(w, http.StatusNotFound, errorResponse("not_found", err.Error()))
	case errors.As(err, &validation):
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse("validation_error", err.Error()))
	case errors.As(err, &conflict):
		writeJSON(w, http.StatusConflict, errorResponse("conflict", err.Error()))
	case errors.As(err, &authz):
		writeJSON(w, http.StatusForbidden, errorResponse("forbidden", err.Error()))
	default:
		slog.Error("unhandled internal error", slog.String("error", err.Error()))
		writeJSON(w, http.StatusInternalServerError, errorResponse("internal_error", "an unexpected error occurred"))
	}
}

// errorResponse builds a standard error response payload.
func errorResponse(code, message string) map[string]any {
	return map[string]any{
		"error":   code,
		"message": message,
	}
}

// parseIntQuery parses an integer query parameter with a default fallback.
func parseIntQuery(r *http.Request, key string, defaultVal int) int {
	val := r.URL.Query().Get(key)
	if val == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal
	}
	return n
}

// listResponse builds a standard paginated list response.
func listResponse[T any](data []T, total, limit, offset int) map[string]any {
	return map[string]any{
		"data":     data,
		"total":    total,
		"has_more": offset+limit < total,
	}
}
