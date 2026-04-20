// Package service implements the business logic layer for the Sprachfreund application.
package service

import (
	"context"
	"time"
)

// HealthStatus represents the result of a health check.
type HealthStatus struct {
	Status    string
	Version   string
	Timestamp time.Time
}

// HealthChecker defines the interface for checking downstream dependency health.
type HealthChecker interface {
	PingDB(ctx context.Context) error
	PingCache(ctx context.Context) error
}

// HealthService provides health check functionality for the API.
type HealthService struct {
	checker HealthChecker
	version string
}

// NewHealthService creates a new HealthService with the given dependency checker and app version.
func NewHealthService(checker HealthChecker, version string) *HealthService {
	return &HealthService{
		checker: checker,
		version: version,
	}
}

// Check performs health checks against all downstream dependencies and returns
// the overall health status of the service.
func (s *HealthService) Check(ctx context.Context) *HealthStatus {
	status := "ok"

	if err := s.checker.PingDB(ctx); err != nil {
		status = "degraded"
	}

	if err := s.checker.PingCache(ctx); err != nil {
		status = "degraded"
	}

	return &HealthStatus{
		Status:    status,
		Version:   s.version,
		Timestamp: time.Now().UTC(),
	}
}
