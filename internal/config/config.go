// Package config reads the service settings from environment variables.
package config

import (
	"cmp"
	"fmt"
	"log/slog"
)

const minAdminTokenLength = 32

// Config holds the service settings.
type Config struct {
	AdminToken string
	DBPath     string
	LogLevel   slog.Level
	Port       string
}

// Load reads the settings with getenv, using defaults for unset values.
func Load(getenv func(string) string) (Config, error) {
	adminToken := getenv("ATOLLA_STATS_ADMIN_TOKEN")
	if len(adminToken) < minAdminTokenLength {
		return Config{}, fmt.Errorf(
			"%w: must be at least %d characters",
			ErrInvalidAdminToken,
			minAdminTokenLength,
		)
	}

	var level slog.Level
	if err := level.UnmarshalText(
		[]byte(cmp.Or(getenv("ATOLLA_STATS_LOG_LEVEL"), "info")),
	); err != nil {
		return Config{}, fmt.Errorf("%w: %w", ErrInvalidLogLevel, err)
	}

	return Config{
		AdminToken: adminToken,
		DBPath:     cmp.Or(getenv("ATOLLA_STATS_DB_PATH"), "atolla-stats.db"),
		LogLevel:   level,
		Port:       cmp.Or(getenv("ATOLLA_STATS_PORT"), "9199"),
	}, nil
}
