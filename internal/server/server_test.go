package server_test

import (
	"context"
	"log/slog"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/tx3stn/atolla-stats/internal/server"
)

func TestRunReturnsNilWhenContextIsCancelled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	srv := server.New("127.0.0.1:0", http.NotFoundHandler(), slog.New(slog.DiscardHandler))
	errs := make(chan error, 1)

	go func() { errs <- srv.Run(ctx) }()

	cancel()

	require.NoError(t, <-errs)
}
