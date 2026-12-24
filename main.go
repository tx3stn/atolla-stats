// Atolla-stats collects listens from atolla and other ListenBrainz clients.
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/tx3stn/atolla-stats/internal/api"
	"github.com/tx3stn/atolla-stats/internal/config"
	"github.com/tx3stn/atolla-stats/internal/listens"
	"github.com/tx3stn/atolla-stats/internal/server"
	"github.com/tx3stn/atolla-stats/internal/stats"
	"github.com/tx3stn/atolla-stats/internal/store"
	"github.com/tx3stn/atolla-stats/internal/tokens"
)

// version is the build version, injected at build time via -ldflags
// (-X main.version=...).
var version = "dev"

func main() {
	if err := Run(context.Background(), os.Getenv, os.Stderr); err != nil {
		os.Exit(1)
	}
}

// Run serves until ctx is done or the process gets SIGINT or SIGTERM. It writes any
// error to stderr before returning it, so main only has to set the exit code.
func Run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	cfg, err := config.Load(getenv)
	if err != nil {
		err = fmt.Errorf("loading config: %w", err)
		_, _ = fmt.Fprintln(stderr, err)

		return err
	}

	logger := slog.New(slog.NewJSONHandler(stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))

	if err := serve(ctx, cfg, logger); err != nil {
		logger.Error("service stopped", slog.Any("error", err))

		return err
	}

	return nil
}

func serve(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger.Info("starting", slog.String("version", version))

	db, err := store.Open(ctx, cfg.DBPath)
	if err != nil {
		return fmt.Errorf("opening store: %w", err)
	}

	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("closing store", slog.Any("error", err))
		}
	}()

	tokenService := tokens.NewService(db)
	handler := api.NewHandler(
		logger,
		cfg.AdminToken,
		tokenService,
		tokenService,
		listens.NewService(db),
		stats.NewService(db),
	)

	srv := server.New(":"+cfg.Port, handler, logger)
	if err := srv.Run(ctx); err != nil {
		return fmt.Errorf("running server: %w", err)
	}

	return nil
}
