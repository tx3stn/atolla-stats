package config_test

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tx3stn/atolla-stats/internal/config"
)

func TestLoad(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		env           map[string]string
		expected      config.Config
		expectedError error
	}{
		"ReturnsDefaultsWhenUnset": {
			env:      map[string]string{},
			expected: config.Config{LogLevel: slog.LevelInfo, Port: "9199"},
		},
		"ReturnsValuesWhenSet": {
			env: map[string]string{
				"ATOLLA_STATS_LOG_LEVEL": "debug",
				"ATOLLA_STATS_PORT":      "8080",
			},
			expected: config.Config{LogLevel: slog.LevelDebug, Port: "8080"},
		},
		"ReturnsErrorWhenLogLevelInvalid": {
			env:           map[string]string{"ATOLLA_STATS_LOG_LEVEL": "loud"},
			expected:      config.Config{},
			expectedError: config.ErrInvalidLogLevel,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			actual, err := config.Load(func(key string) string { return tc.env[key] })
			require.ErrorIs(t, err, tc.expectedError)
			assert.Equal(t, tc.expected, actual)
		})
	}
}
