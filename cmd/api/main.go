package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"webrtc-log-analyzer/internal/app"
	"webrtc-log-analyzer/internal/config"
	"webrtc-log-analyzer/internal/utils"
	"webrtc-log-analyzer/pkg/logger"

	"github.com/rs/zerolog"
	"golang.org/x/sync/errgroup"
)

func main() {
	// Initialize configuration and logger
	cfg := config.LoadConfig()
	logger.InitLogger(logger.LoggerConfig{
		Level:      zerolog.InfoLevel,
		Filename:   "app.log",
		MaxSize:    10,
		MaxBackups: 5,
		MaxAge:     7,
		Compress:   true,
		IsDev:      utils.GetEnv("APP_ENV", "development"),
	})

	// Initialize application
	application, err := app.NewApp(&cfg)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("❌ Failed to initialize application")
	}

	// Context quản lý lifecycle
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	g, ctx := errgroup.WithContext(ctx)

	// HTTP server
	g.Go(func() error {
		return application.Run(ctx)
	})

	// Wait for shutdown or error
	if err := g.Wait(); err != nil {
		logger.Log.Fatal().Err(err).Msg("❌ Application exited with error")
	}

	logger.Log.Info().Msg("👋 Application stopped gracefully")
}
