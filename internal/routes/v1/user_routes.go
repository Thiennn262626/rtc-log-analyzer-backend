package v1

import (
	handlerv1 "webrtc-log-analyzer/internal/handler"
	"webrtc-log-analyzer/internal/middleware"

	"github.com/gofiber/fiber/v3"
)

type UserRoutes struct {
	handler *handlerv1.UserHandler
}

func NewUserRoutes(handler handlerv1.UserHandler) *UserRoutes {
	return &UserRoutes{
		handler: &handler,
	}
}

func (r *UserRoutes) Register(v1 fiber.Router) {
	user := v1.Group("/user", middleware.AuthMiddleware())
	{
		user.Get("/info", r.handler.GetUserInfo)
	}
}
