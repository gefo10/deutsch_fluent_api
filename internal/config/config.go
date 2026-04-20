// Package config handles loading and validating application configuration
// from environment variables and .env files.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration values.
type Config struct {
	App       AppConfig
	Database  DatabaseConfig
	Redis     RedisConfig
	CORS      CORSConfig
	JWT       JWTConfig
	Anthropic AnthropicConfig
	Gemini    GeminiConfig
	Tutor     TutorConfig
}

// JWTConfig holds JWT signing and expiry settings.
type JWTConfig struct {
	Secret          string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

// AnthropicConfig holds Anthropic API connection settings.
type AnthropicConfig struct {
	APIKey    string
	Model     string
	MaxTokens int
}

// GeminiConfig holds Google Gemini API connection settings.
type GeminiConfig struct {
	APIKey    string
	Model     string
	MaxTokens int
}

// TutorConfig holds provider selection for the AI tutor.
type TutorConfig struct {
	// Provider selects the LLM backend: "anthropic" or "gemini".
	Provider string
}

// AppConfig holds general application settings.
type AppConfig struct {
	Env     string
	Port    int
	Version string
}

// DatabaseConfig holds PostgreSQL connection settings.
type DatabaseConfig struct {
	URL      string
	MaxConns int32
	MinConns int32
}

// RedisConfig holds Redis connection settings.
type RedisConfig struct {
	URL string
}

// CORSConfig holds CORS settings.
type CORSConfig struct {
	AllowedOrigins []string
}

// Load reads configuration from the environment. In development, it loads
// .env first. Returns an error if any required values are missing or invalid.
func Load() (*Config, error) {
	// Best-effort load of .env — not an error if missing.
	_ = godotenv.Load()

	port, err := strconv.Atoi(getEnv("APP_PORT", "8080"))
	if err != nil {
		return nil, fmt.Errorf("invalid APP_PORT: %w", err)
	}

	dbMaxConns, err := strconv.ParseInt(getEnv("DATABASE_MAX_CONNS", "10"), 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid DATABASE_MAX_CONNS: %w", err)
	}

	dbMinConns, err := strconv.ParseInt(getEnv("DATABASE_MIN_CONNS", "2"), 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid DATABASE_MIN_CONNS: %w", err)
	}

	databaseURL := getEnv("DATABASE_URL", "")
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	redisURL := getEnv("REDIS_URL", "")
	if redisURL == "" {
		return nil, fmt.Errorf("REDIS_URL is required")
	}

	originsRaw := getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")
	origins := strings.Split(originsRaw, ",")
	for i := range origins {
		origins[i] = strings.TrimSpace(origins[i])
	}

	jwtSecret := getEnv("JWT_SECRET", "")
	appEnv := getEnv("APP_ENV", "development")
	if jwtSecret == "" {
		if appEnv == "production" {
			return nil, fmt.Errorf("JWT_SECRET is required in production")
		}
		jwtSecret = "dev-secret-do-not-use-in-production"
	}

	accessTTL, err := time.ParseDuration(getEnv("JWT_ACCESS_TOKEN_TTL", "15m"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_ACCESS_TOKEN_TTL: %w", err)
	}

	refreshTTL, err := time.ParseDuration(getEnv("JWT_REFRESH_TOKEN_TTL", "720h"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_REFRESH_TOKEN_TTL: %w", err)
	}

	anthropicMaxTokens, err := strconv.Atoi(getEnv("ANTHROPIC_MAX_TOKENS", "1024"))
	if err != nil {
		return nil, fmt.Errorf("invalid ANTHROPIC_MAX_TOKENS: %w", err)
	}

	geminiMaxTokens, err := strconv.Atoi(getEnv("GEMINI_MAX_TOKENS", "1024"))
	if err != nil {
		return nil, fmt.Errorf("invalid GEMINI_MAX_TOKENS: %w", err)
	}

	return &Config{
		App: AppConfig{
			Env:     appEnv,
			Port:    port,
			Version: getEnv("APP_VERSION", "0.0.0"),
		},
		JWT: JWTConfig{
			Secret:          jwtSecret,
			AccessTokenTTL:  accessTTL,
			RefreshTokenTTL: refreshTTL,
		},
		Database: DatabaseConfig{
			URL:      databaseURL,
			MaxConns: int32(dbMaxConns),
			MinConns: int32(dbMinConns),
		},
		Redis: RedisConfig{
			URL: redisURL,
		},
		CORS: CORSConfig{
			AllowedOrigins: origins,
		},
		Anthropic: AnthropicConfig{
			APIKey:    getEnv("ANTHROPIC_API_KEY", ""),
			Model:     getEnv("ANTHROPIC_MODEL", "claude-sonnet-4-6"),
			MaxTokens: anthropicMaxTokens,
		},
		Gemini: GeminiConfig{
			APIKey:    getEnv("GEMINI_API_KEY", ""),
			Model:     getEnv("GEMINI_MODEL", "gemini-2.0-flash"),
			MaxTokens: geminiMaxTokens,
		},
		Tutor: TutorConfig{
			Provider: getEnv("TUTOR_PROVIDER", "anthropic"),
		},
	}, nil
}

// IsDevelopment returns true if the application is running in development mode.
func (c *Config) IsDevelopment() bool {
	return c.App.Env == "development"
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
