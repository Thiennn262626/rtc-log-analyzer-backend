package routes

import (
	"webrtc-log-analyzer/pkg/response"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

type Route interface {
	Register(r fiber.Router)
}

// NewFiberApp creates a Fiber engine configured with centralized error handling and request limits.
func NewFiberApp() *fiber.App {
	return fiber.New(fiber.Config{
		AppName:      "webrtc-log-analyzer",
		BodyLimit:    256 * 1024 * 1024,
		ErrorHandler: response.ErrorHandler,
	})
}

func RegisterRoutes(app *fiber.App, routes ...Route) {
	app.Use(requestid.New())
	app.Use(recover.New(recover.Config{EnableStackTrace: true}))
	app.Use(logger.New())
	app.Use(cors.New())

	app.Get("/health", func(ctx fiber.Ctx) error {
		return response.OK(ctx, fiber.Map{"status": "healthy"}, "Service is healthy")
	})

	v1 := app.Group("/api/v1")

	for _, route := range routes {
		route.Register(v1)
	}
}
