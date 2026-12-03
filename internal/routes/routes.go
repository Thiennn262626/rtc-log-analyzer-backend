package routes

import (
	"webrtc-log-analyzer/pkg/response"
	"webrtc-log-analyzer/web"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

type Route interface {
	Register(r fiber.Router)
}

// NewFiberApp khởi tạo Fiber engine với xử lý lỗi tập trung và giới hạn dung lượng request.
func NewFiberApp() *fiber.App {
	return fiber.New(fiber.Config{
		AppName:      "webrtc-log-analyzer",
		BodyLimit:    256 * 1024 * 1024,
		ErrorHandler: response.ErrorHandler,
	})
}

// RegisterRoutes đăng ký middleware toàn cục và các route của ứng dụng.
func RegisterRoutes(app *fiber.App, routes ...Route) {
	app.Use(requestid.New())
	app.Use(recover.New(recover.Config{EnableStackTrace: true}))
	app.Use(logger.New())
	app.Use(cors.New())

	app.Use(compress.New())

	app.Get("/health", serveHealth)
	app.Get("/dashboard", serveDashboard)

	v1 := app.Group("/api/v1")

	for _, route := range routes {
		route.Register(v1)
	}
}

func serveDashboard(ctx fiber.Ctx) error {
	ctx.Type("html", "utf-8")
	return ctx.Send(web.DashboardHTML)
}

func serveHealth(ctx fiber.Ctx) error {
	return response.OK(ctx, fiber.Map{"status": "healthy"}, "Service is healthy")
}
