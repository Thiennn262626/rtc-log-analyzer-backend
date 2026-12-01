package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
)

func AuthMiddleware() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		authHeader := strings.TrimSpace(ctx.Get("Authorization"))
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized: missing or invalid Bearer token",
			})
		}

		tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if tokenString == "" {
			return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized: empty token",
			})
		}

		// TODO: Thay bằng logic verify JWT / token thực tế của bạn
		//claims, err := verifyToken(tokenString)
		//if err != nil {
		//	return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		//		"error": "Unauthorized: invalid or expired token",
		//	})
		//}

		// Lưu thông tin người dùng để các handler phía sau sử dụng qua ctx.Locals("user")
		//ctx.Locals("user", claims)

		return ctx.Next()
	}
}
