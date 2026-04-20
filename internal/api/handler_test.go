package api_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/evtim/sprachfreund-api/internal/api"
	"github.com/evtim/sprachfreund-api/internal/service"
)

type mockChecker struct {
	dbErr    error
	cacheErr error
}

func (m *mockChecker) PingDB(_ context.Context) error    { return m.dbErr }
func (m *mockChecker) PingCache(_ context.Context) error { return m.cacheErr }

func TestGetHealth(t *testing.T) {
	tests := []struct {
		name       string
		dbErr      error
		cacheErr   error
		wantCode   int
		wantStatus string
	}{
		{
			name:       "healthy returns 200",
			wantCode:   http.StatusOK,
			wantStatus: "ok",
		},
		{
			name:       "unhealthy returns 503",
			dbErr:      assert.AnError,
			wantCode:   http.StatusServiceUnavailable,
			wantStatus: "degraded",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checker := &mockChecker{dbErr: tt.dbErr, cacheErr: tt.cacheErr}
			healthSvc := service.NewHealthService(checker, "0.1.0")
			logger := slog.Default()
			handler := api.NewHandler(nil, healthSvc, nil, nil, nil, nil, nil, logger)

			req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
			rec := httptest.NewRecorder()

			handler.GetHealth(rec, req)

			require.Equal(t, tt.wantCode, rec.Code)

			var body map[string]any
			err := json.NewDecoder(rec.Body).Decode(&body)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, body["status"])
			assert.Equal(t, "0.1.0", body["version"])
			assert.NotEmpty(t, body["timestamp"])
		})
	}
}
