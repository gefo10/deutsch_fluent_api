package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"

	"github.com/evtim/sprachfreund-api/internal/auth"
	"github.com/evtim/sprachfreund-api/internal/middleware"
)

// NewRouter creates and configures the Chi router with all middleware and routes.
// isDev enables the X-Dev-User-ID bypass header on protected routes.
func NewRouter(handler *Handler, logger *slog.Logger, allowedOrigins []string, tokenManager *auth.TokenManager, isDev bool) http.Handler {
	r := chi.NewRouter()

	// Global middleware stack — order matters.
	r.Use(middleware.RequestID)
	r.Use(middleware.Recovery(logger))
	r.Use(middleware.StructuredLogger(logger))
	r.Use(chimiddleware.RealIP)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1MB
			next.ServeHTTP(w, r)
		})
	})
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID", "X-Dev-User-ID"},
		ExposedHeaders:   []string{"X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Public routes — no auth required.
	r.Get("/healthz", handler.GetHealth)
	r.Get("/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		http.ServeFile(w, r, "api/openapi.yaml")
	})
	r.Get("/docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write(swaggerUI)
	})
	r.With(httprate.LimitByIP(10, time.Minute)).Post("/auth/register", handler.Register)
	r.With(httprate.LimitByIP(10, time.Minute)).Post("/auth/login", handler.Login)
	r.Post("/auth/refresh", handler.RefreshToken)
	r.Post("/auth/logout", handler.Logout)

	// Protected routes — require Bearer JWT (or X-Dev-User-ID in dev mode).
	r.Group(func(r chi.Router) {
		r.Use(middleware.DevBypass(isDev))
		r.Use(middleware.Authenticate(tokenManager))

		// Auth routes (protected).
		r.Get("/auth/me", handler.GetMe)

		// User routes.
		r.Route("/users/{user_id}", func(r chi.Router) {
			r.Use(requireOwnership)
			r.Get("/", handler.GetUser)
			r.Put("/", handler.UpdateUser)
			r.Get("/profile", handler.GetUserProfile)
			r.Get("/stats", handler.GetUserStats)
			r.Get("/conversations", handler.ListUserConversations)
		})

		// Topic routes.
		r.Route("/topics", func(r chi.Router) {
			r.Get("/", handler.ListTopics)
			r.With(requireAdmin).Post("/", handler.CreateTopic)
			r.Route("/{topic_id}", func(r chi.Router) {
				r.Get("/", handler.GetTopic)
				r.With(requireAdmin).Put("/", handler.UpdateTopic)
				r.With(requireAdmin).Delete("/", handler.DeactivateTopic)
			})
		})

		// Conversation routes.
		r.Post("/conversations", handler.StartConversation)
		r.Route("/conversations/{conversation_id}", func(r chi.Router) {
			r.Get("/", handler.GetConversation)
			r.Post("/messages", handler.AddMessage)
			r.Put("/complete", handler.CompleteConversation)
			r.Post("/chat", handler.ChatWithTutor)
			r.Post("/chat/stream", handler.ChatWithTutorStream)
			r.Get("/corrections", handler.ListConversationCorrections)
			r.Post("/corrections", handler.CreateCorrection)
			r.Get("/summary", handler.GetConversationSummary)
		})
	})

	return r
}

// requireAdmin is a Chi middleware that checks if the authenticated user has the "admin" role.
// Returns 403 Forbidden if the user is not an admin.
func requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if middleware.RoleFromContext(r.Context()) != "admin" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error":   "forbidden",
				"message": "admin access required",
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// requireOwnership is a Chi middleware that verifies the authenticated user matches
// the {user_id} URL parameter. Returns 403 if they don't match.
func requireOwnership(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authUserID := middleware.UserIDFromContext(r.Context())
		urlUserID := chi.URLParam(r, "user_id")
		if authUserID != urlUserID {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error":   "forbidden",
				"message": "access denied",
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// swaggerUI is a minimal HTML page that loads Swagger UI from a CDN and points it at /openapi.yaml.
var swaggerUI = []byte(`<!DOCTYPE html>
<html>
<head>
  <title>Sprachfreund API Docs</title>
  <meta charset="utf-8"/>
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist/swagger-ui.css">
</head>
<body>
<div id="swagger-ui"></div>
<script src="https://unpkg.com/swagger-ui-dist/swagger-ui-bundle.js"></script>
<script>
  SwaggerUIBundle({ url: "/openapi.yaml", dom_id: "#swagger-ui", presets: [SwaggerUIBundle.presets.apis, SwaggerUIBundle.SwaggerUIStandalonePreset] })
</script>
</body>
</html>
`)
