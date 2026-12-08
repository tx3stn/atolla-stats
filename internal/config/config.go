// Package config reads the service settings from environment variables.
package config

import (
	"cmp"
	"fmt"
	"log/slog"
)

// Config holds the service settings.
type Config struct {
	LogLevel slog.Level
	Port     string
}

// Load reads the settings with getenv, using defaults for unset values.
func Load(getenv func(string) string) (Config, error) {
	var level slog.Level
	if err := level.UnmarshalText(
		[]byte(cmp.Or(getenv("ATOLLA_STATS_LOG_LEVEL"), "info")),
	); err != nil {
		return Config{}, fmt.Errorf("%w: %w", ErrInvalidLogLevel, err)
	}

	return Config{
		LogLevel: level,
		Port:     cmp.Or(getenv("ATOLLA_STATS_PORT"), "9199"),
	}, nil
}
