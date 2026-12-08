package server_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tx3stn/atolla-stats/internal/server"
)

// firstPort sits below the range the OS picks ports from for :0 listeners and outgoing
// connections, so nothing else on the machine is given a test's port while it's in use.
const firstPort = 29200

// nextPort gives each test its own port.
var nextPort atomic.Int32

// client doesn't keep connections alive. A pooled client can leave a connection open that
// never sends a request, and Shutdown waits up to 5 seconds for one of those.
var client = &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}

func TestRunReturnsNilWhenContextIsCancelled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	srv := server.New("127.0.0.1:0", http.NotFoundHandler(), slog.New(slog.DiscardHandler))
	errs := make(chan error, 1)

	go func() { errs <- srv.Run(ctx) }()

	cancel()

	require.NoError(t, <-errs)
}

func TestRunLogsRequestStatus(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		handler        http.HandlerFunc
		expectedStatus int
	}{
		"LogsFirstStatusWhenHeaderWrittenTwice": {
			handler:        writeHeaderTwice,
			expectedStatus: http.StatusCreated,
		},
		"LogsOKWhenHandlerFlushesThroughResponseController": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				if err := http.NewResponseController(w).Flush(); err != nil {
					w.WriteHeader(http.StatusInternalServerError)
				}
			},
			expectedStatus: http.StatusOK,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var logs bytes.Buffer

			logger := slog.New(
				slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}),
			)
			baseURL, stop := startServer(t, tc.handler, logger)

			status := getStatus(t, baseURL)

			stop()

			assert.Equal(t, tc.expectedStatus, status)
			assert.Contains(t, logs.String(), fmt.Sprintf(`"status":%d`, tc.expectedStatus))
		})
	}
}

func TestRunLogsHTTPServerErrorsAsJSON(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	baseURL, stop := startServer(t, http.HandlerFunc(writeHeaderTwice), logger)

	getStatus(t, baseURL)

	stop()

	assert.Contains(
		t,
		logs.String(),
		`"level":"ERROR","msg":"http: superfluous response.WriteHeader call`,
	)
}

// writeHeaderTwice makes net/http log a superfluous WriteHeader call.
func writeHeaderTwice(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusCreated)
	w.WriteHeader(http.StatusInternalServerError)
}

// startServer runs handler on its own port and returns the base URL and a func that stops
// the server and waits for it to finish.
func startServer(t *testing.T, handler http.Handler, logger *slog.Logger) (string, func()) {
	t.Helper()

	addr := "127.0.0.1:" + strconv.Itoa(firstPort+int(nextPort.Add(1)))
	ctx, cancel := context.WithCancel(t.Context())
	errs := make(chan error, 1)

	go func() { errs <- server.New(addr, handler, logger).Run(ctx) }()

	return "http://" + addr, func() {
		cancel()
		require.NoError(t, <-errs)
	}
}

// getStatus sends one GET to url once the server is accepting connections, and returns
// the response status.
func getStatus(t *testing.T, url string) int {
	t.Helper()

	var status int

	require.Eventually(t, func() bool {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
		if err != nil {
			return false
		}

		resp, err := client.Do(req)
		if err != nil {
			return false
		}

		_ = resp.Body.Close()
		status = resp.StatusCode

		return true
	}, 5*time.Second, 10*time.Millisecond)

	return status
}
