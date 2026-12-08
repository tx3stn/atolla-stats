// package main is the entrypoint for the service.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/tx3stn/atolla-stats/internal/api"
	"github.com/tx3stn/atolla-stats/internal/config"
	"github.com/tx3stn/atolla-stats/internal/server"
	"github.com/tx3stn/atolla-stats/internal/store"
	"github.com/tx3stn/atolla-stats/internal/tokens"
)

// version is the build version, injected at build time via -ldflags
// (-X main.version=...).
var version = "dev"

func main() {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "loading config: %v\n", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))

	if err := run(cfg, logger); err != nil {
		logger.Error("service stopped", slog.Any("error", err))
		os.Exit(1)
	}
}

func run(cfg config.Config, logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger.Info("starting", slog.String("version", version))

	db, err := store.Open(ctx, cfg.DBPath)
	if err != nil {
		return fmt.Errorf("error opening store: %w", err)
	}

	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("closing store", slog.Any("error", err))
		}
	}()

	handler := api.NewHandler(logger, cfg.AdminToken, tokens.NewService(db))

	srv := server.New(":"+cfg.Port, handler, logger)
	if err := srv.Run(ctx); err != nil {
		return fmt.Errorf("error running server: %w", err)
	}

	return nil
}
