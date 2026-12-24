package api_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/tx3stn/atolla-stats/internal/api"
	"github.com/tx3stn/atolla-stats/internal/api/apitest"
)

func TestGetHealthz(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()

	handler := api.NewHandler(
		slog.New(slog.DiscardHandler),
		adminToken,
		apitest.NewMockTokenManager(t),
		apitest.NewMockTokenVerifier(t),
		apitest.NewMockListenSubmitter(t),
		apitest.NewMockStatsReader(t),
	)

	handler.ServeHTTP(
		rec,
		httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil),
	)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"status":"ok"}`, rec.Body.String())
}
