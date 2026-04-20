package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/evtim/sprachfreund-api/internal/service"
)

type mockHealthChecker struct {
	dbErr    error
	cacheErr error
}

func (m *mockHealthChecker) PingDB(_ context.Context) error {
	return m.dbErr
}

func (m *mockHealthChecker) PingCache(_ context.Context) error {
	return m.cacheErr
}

func TestHealthService_Check(t *testing.T) {
	tests := []struct {
		name       string
		dbErr      error
		cacheErr   error
		wantStatus string
	}{
		{
			name:       "all healthy returns ok",
			dbErr:      nil,
			cacheErr:   nil,
			wantStatus: "ok",
		},
		{
			name:       "database down returns degraded",
			dbErr:      errors.New("connection refused"),
			cacheErr:   nil,
			wantStatus: "degraded",
		},
		{
			name:       "cache down returns degraded",
			dbErr:      nil,
			cacheErr:   errors.New("connection refused"),
			wantStatus: "degraded",
		},
		{
			name:       "both down returns degraded",
			dbErr:      errors.New("connection refused"),
			cacheErr:   errors.New("connection refused"),
			wantStatus: "degraded",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checker := &mockHealthChecker{dbErr: tt.dbErr, cacheErr: tt.cacheErr}
			svc := service.NewHealthService(checker, "0.1.0")

			result := svc.Check(context.Background())

			require.NotNil(t, result)
			assert.Equal(t, tt.wantStatus, result.Status)
			assert.Equal(t, "0.1.0", result.Version)
			assert.False(t, result.Timestamp.IsZero())
		})
	}
}
