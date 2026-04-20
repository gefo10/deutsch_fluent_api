package repository

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"

	"github.com/evtim/sprachfreund-api/internal/config"
)

// NewRedisClient creates a new Redis client configured from the given Redis config.
// The caller is responsible for closing the client when it is no longer needed.
func NewRedisClient(ctx context.Context, cfg config.RedisConfig) (*redis.Client, error) {
	opts, err := redis.ParseURL(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("parsing redis URL: %w", err)
	}

	client := redis.NewClient(opts)

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("pinging redis: %w", err)
	}

	return client, nil
}
