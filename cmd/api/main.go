package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"webrtc-log-analyzer/internal/app"
	"webrtc-log-analyzer/internal/config"
	"webrtc-log-analyzer/pkg/logger"

	"golang.org/x/sync/errgroup"
)

func main() {
	// Initialize configuration
	cfg := config.LoadConfig()

	// Initialize application
	application, err := app.NewApp(&cfg)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("Failed to initialize application")
	}

	// context quản lý lifecycle
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	g, ctx := errgroup.WithContext(ctx)

	// HTTP server
	g.Go(func() error {
		if err := application.Run(ctx); err != nil {
			logger.Log.Fatal().Err(err).Msg("Application run failed")
		}
		return nil
	})

	// wait
	if err := g.Wait(); err != nil {
		logger.Log.Warn().Err(err).Msg("⚠️ failed to stop application")
	}
}
