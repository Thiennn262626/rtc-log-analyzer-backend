package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
)

type Route interface {
	Register(r *fiber.Router)
}

func RegisterRoutes(app *fiber.App, routes ...Route) {
	app.Use(logger.New())
	app.Use(cors.New())

	v1 := app.Group("/api/v1")

	for _, route := range routes {
		route.Register(&v1)
	}
}
