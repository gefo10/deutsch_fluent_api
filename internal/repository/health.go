package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// HealthRepository provides health check pings for database and cache dependencies.
// It implements the service.HealthChecker interface.
type HealthRepository struct {
	db    *pgxpool.Pool
	cache *redis.Client
}

// NewHealthRepository creates a new HealthRepository with the given database pool
// and Redis client.
func NewHealthRepository(db *pgxpool.Pool, cache *redis.Client) *HealthRepository {
	return &HealthRepository{
		db:    db,
		cache: cache,
	}
}

// PingDB checks connectivity to the PostgreSQL database.
func (r *HealthRepository) PingDB(ctx context.Context) error {
	return r.db.Ping(ctx)
}

// PingCache checks connectivity to the Redis cache.
func (r *HealthRepository) PingCache(ctx context.Context) error {
	return r.cache.Ping(ctx).Err()
}
