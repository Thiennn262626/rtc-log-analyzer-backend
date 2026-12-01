package app

import (
	"context"
	"fmt"
	"webrtc-log-analyzer/internal/config"
	"webrtc-log-analyzer/internal/database"
	"webrtc-log-analyzer/internal/routes"

	"github.com/gofiber/fiber/v3"
)

type Module interface {
	Routes() routes.Route
}
type Application struct {
	cfg     *config.Config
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

	clDvicer, err := database.NewClickHouse(cfg)

	engine := fiber.New(fiber.Config{})

	mc := NewModuleContext(cfg, mongoDB, clDvicer)
	// 5. Khởi tạo các Modules chuẩn theo setup của dự án
	modules := []Module{
		NewUserModule(mc),
	}
	// 6. Đăng ký toàn bộ Middlewares & Routes qua hàm routes.RegisterRoutes
	routes.RegisterRoutes(engine, getModuleRoutes(modules)...)

	return &Application{
		cfg:    cfg,
		server: engine,
	}, nil
}

func (app *Application) Run(ctx context.Context) error {

}
