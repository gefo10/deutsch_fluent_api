// Package main is the entrypoint for the Sprachfreund API server.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/evtim/sprachfreund-api/internal/api"
	"github.com/evtim/sprachfreund-api/internal/auth"
	"github.com/evtim/sprachfreund-api/internal/config"
	"github.com/evtim/sprachfreund-api/internal/repository"
	"github.com/evtim/sprachfreund-api/internal/service"
	"github.com/evtim/sprachfreund-api/internal/tutor"
)

// buildTutorClient instantiates the correct AI backend based on cfg.Tutor.Provider.
// Returns the client, the active model name, and any error.
func buildTutorClient(ctx context.Context, cfg *config.Config, logger *slog.Logger) (service.TutorClient, string, error) {
	switch cfg.Tutor.Provider {
	case "gemini":
		if cfg.Gemini.APIKey == "" {
			return nil, "", fmt.Errorf("TUTOR_PROVIDER=gemini but GEMINI_API_KEY is not set")
		}
		c, err := tutor.NewGeminiClient(ctx, cfg.Gemini.APIKey, cfg.Gemini.Model, cfg.Gemini.MaxTokens, logger)
		if err != nil {
			return nil, "", fmt.Errorf("creating gemini client: %w", err)
		}
		return c, cfg.Gemini.Model, nil
	default: // "anthropic"
		if cfg.Anthropic.APIKey == "" {
			return nil, "", fmt.Errorf("TUTOR_PROVIDER=anthropic but ANTHROPIC_API_KEY is not set")
		}
		c, err := tutor.NewClient(cfg.Anthropic.APIKey, cfg.Anthropic.Model, cfg.Anthropic.MaxTokens, logger)
		if err != nil {
			return nil, "", fmt.Errorf("creating anthropic client: %w", err)
		}
		return c, cfg.Anthropic.Model, nil
	}
}

func main() {
	if err := run(); err != nil {
		slog.Error("fatal error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Load configuration.
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	// Set up structured logger.
	logLevel := slog.LevelInfo
	if cfg.IsDevelopment() {
		logLevel = slog.LevelDebug
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))
	slog.SetDefault(logger)

	logger.Info("starting sprachfreund-api",
		slog.String("env", cfg.App.Env),
		slog.String("version", cfg.App.Version),
		slog.Int("port", cfg.App.Port),
	)

	// Connect to PostgreSQL.
	dbPool, err := repository.NewPostgresPool(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("connecting to postgres: %w", err)
	}
	defer dbPool.Close()
	logger.Info("connected to postgres")

	// Run database migrations before any repository or service is initialised.
	// This is safe to call on every startup — goose is a no-op when all
	// migrations are already applied.
	if err := repository.RunMigrations(ctx, cfg.Database.URL, "migrations"); err != nil {
		return fmt.Errorf("running migrations: %w", err)
	}
	logger.Info("database migrations up to date")

	// Connect to Redis.
	redisClient, err := repository.NewRedisClient(ctx, cfg.Redis)
	if err != nil {
		return fmt.Errorf("connecting to redis: %w", err)
	}
	defer func() { _ = redisClient.Close() }()
	logger.Info("connected to redis")

	// Repositories.
	healthRepo := repository.NewHealthRepository(dbPool, redisClient)
	userRepo := repository.NewPostgresUserRepository(dbPool)
	topicRepo := repository.NewPostgresTopicRepository(dbPool)
	convRepo := repository.NewPostgresConversationRepository(dbPool)
	correctionRepo := repository.NewPostgresCorrectionRepository(dbPool)
	refreshTokenRepo := repository.NewPostgresRefreshTokenRepository(dbPool)

	// Auth.
	tokenMgr := auth.NewTokenManager(cfg.JWT.Secret, cfg.JWT.AccessTokenTTL, cfg.JWT.RefreshTokenTTL)
	if cfg.IsDevelopment() && cfg.JWT.Secret == "dev-secret-do-not-use-in-production" {
		logger.Warn("using default JWT secret — set JWT_SECRET in .env for anything beyond local testing")
	}

	// Services.
	healthSvc := service.NewHealthService(healthRepo, cfg.App.Version)
	userSvc := service.NewUserService(userRepo, logger)
	authSvc := service.NewAuthService(userRepo, refreshTokenRepo, tokenMgr, userSvc, logger)
	topicSvc := service.NewTopicService(topicRepo, logger)
	convSvc := service.NewConversationService(convRepo, userRepo, logger)
	correctionSvc := service.NewCorrectionService(correctionRepo, convRepo, userRepo, logger)

	// Tutor service — provider selected by TUTOR_PROVIDER env var ("anthropic" or "gemini").
	// Server starts even if no API key is configured; the /chat endpoint will return an error.
	var tutorSvc *service.TutorService
	tutorClient, tutorModel, tutorErr := buildTutorClient(ctx, cfg, logger)
	if tutorErr != nil {
		logger.Warn("tutor service disabled", slog.String("reason", tutorErr.Error()))
	} else {
		tutorSvc = service.NewTutorService(tutorClient, convRepo, correctionRepo, userRepo, topicRepo, convSvc, logger)
		logger.Info("tutor service enabled",
			slog.String("provider", cfg.Tutor.Provider),
			slog.String("model", tutorModel),
		)
	}

	// Handler and router.
	handler := api.NewHandler(authSvc, healthSvc, userSvc, topicSvc, convSvc, correctionSvc, tutorSvc, logger)
	router := api.NewRouter(handler, logger, cfg.CORS.AllowedOrigins, tokenMgr, cfg.IsDevelopment())

	// Start HTTP server.
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.App.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown.
	errCh := make(chan error, 1)
	go func() {
		<-ctx.Done()
		logger.Info("shutting down server")

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()

		errCh <- srv.Shutdown(shutdownCtx)
	}()

	logger.Info("server listening", slog.String("addr", srv.Addr))
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server error: %w", err)
	}

	return <-errCh
}
