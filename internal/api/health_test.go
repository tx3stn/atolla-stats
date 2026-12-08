package api_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/tx3stn/atolla-stats/internal/api"
)

func TestGetHealthz(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()

	api.NewHandler(slog.New(slog.DiscardHandler), adminToken).ServeHTTP(
		rec,
		httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil),
	)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"status":"ok"}`, rec.Body.String())
}
