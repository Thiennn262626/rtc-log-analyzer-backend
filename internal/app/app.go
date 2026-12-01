package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
	"webrtc-log-analyzer/internal/config"
	"webrtc-log-analyzer/internal/database"
	"webrtc-log-analyzer/internal/routes"
	"webrtc-log-analyzer/pkg/logger"
	"webrtc-log-analyzer/pkg/s3"

	"github.com/gofiber/fiber/v3"
)

type Module interface {
	Routes() routes.Route
}

type Application struct {
	cfg     *config.Config
	ctx     *ModuleContext
	modules []Module
	server  *fiber.App
}

func getModuleRoutes(modules []Module) []routes.Route {
	var r []routes.Route
	for _, m := range modules {
		r = append(r, m.Routes())
	}
	return r
}

func NewApp(cfg *config.Config) (*Application, error) {
	// 1. Kết nối MongoDB
	mongoDB, err := database.NewMongoDb(cfg)
	if err != nil {
		return nil, fmt.Errorf("connect mongodb failed: %w", err)
	}

	// 2. Kết nối ClickHouse (log cảnh báo nếu chưa sẵn sàng để không chặn các module khác)
	clDriver, err := database.NewClickHouse(cfg)
	if err != nil {
		logger.Log.Warn().Err(err).Msg("⚠️ ClickHouse unavailable; continuing without ClickHouse connection")
	} else {
		logger.Log.Info().Str("database", cfg.ClickHouseDatabase).Msg("✅ Connected to ClickHouse successfully")
	}

	// 3. Khởi tạo S3/MinIO client
	s3Client, err := s3.NewS3Service(s3.Config{
		S3Endpoint:  cfg.S3Endpoint,
		S3AccessKey: cfg.S3AccessKey,
		S3SecretKey: cfg.S3SecretKey,
		S3UseSSL:    cfg.S3UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("init s3 client failed: %w", err)
	}

	// 4. Khởi tạo Fiber engine & ModuleContext
	engine := fiber.New(fiber.Config{
		AppName:   "webrtc-log-analyzer",
		BodyLimit: 256 * 1024 * 1024,
	})

	mc := NewModuleContext(cfg, mongoDB, clDriver, s3Client)

	// 5. Khởi tạo các Modules chuẩn theo setup của dự án
	modules := []Module{
		NewUserModule(mc),
		NewAnalyzerModule(mc),
	}

	// 6. Đăng ký toàn bộ Middlewares & Routes qua hàm routes.RegisterRoutes
	routes.RegisterRoutes(engine, getModuleRoutes(modules)...)

	return &Application{
		cfg:     cfg,
		ctx:     mc,
		modules: modules,
		server:  engine,
	}, nil
}

func (app *Application) Run(ctx context.Context) error {
	addr := ":" + app.cfg.Port
	errCh := make(chan error, 1)

	go func() {
		logger.Log.Info().Str("addr", addr).Msg("🚀 Starting Fiber HTTP server")
		errCh <- app.server.Listen(addr)
	}()

	var runErr error
	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			runErr = err
		}
	case <-ctx.Done():
		logger.Log.Info().Msg("🛑 Shutting down Fiber HTTP server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := app.server.ShutdownWithContext(shutdownCtx); err != nil {
			runErr = fmt.Errorf("server shutdown: %w", err)
		}
		if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) && runErr == nil {
			runErr = err
		}
	}

	app.closeResources()
	return runErr
}

func (app *Application) closeResources() {
	if app.ctx == nil {
		return
	}
	if app.ctx.Mongodb != nil {
		closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := app.ctx.Mongodb.Close(closeCtx); err != nil {
			logger.Log.Warn().Err(err).Msg("⚠️ Failed to close MongoDB connection")
		}
	}
	if app.ctx.ClickHouseDriver != nil {
		if err := app.ctx.ClickHouseDriver.Close(); err != nil {
			logger.Log.Warn().Err(err).Msg("⚠️ Failed to close ClickHouse connection")
		}
	}
}
