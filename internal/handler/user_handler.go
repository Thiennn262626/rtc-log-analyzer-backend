package handler

import (
	servicev1 "webrtc-log-analyzer/internal/service"

	"github.com/gofiber/fiber/v3"
)

type UserHandler struct {
	userService servicev1.UserService
}

func NewUserHandler(userService servicev1.UserService) UserHandler {
	return UserHandler{
		userService: userService,
	}
}

func (h UserHandler) GetUserInfo(ctx fiber.Ctx) error {
	return ctx.JSON(fiber.Map{
		"status":  "ok",
		"message": "user info",
	})
}
