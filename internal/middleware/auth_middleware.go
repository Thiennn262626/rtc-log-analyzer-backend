package middleware

import (
	"strings"
	"webrtc-log-analyzer/pkg/response"

	"github.com/gofiber/fiber/v3"
)

func AuthMiddleware() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		authHeader := strings.TrimSpace(ctx.Get("Authorization"))
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return response.Unauthorized("Thiếu hoặc sai định dạng Bearer token")
		}

		tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if tokenString == "" {
			return response.Unauthorized("Token không được để trống")
		}

		// TODO: Thay bằng logic xác thực JWT/token thực tế
		//claims, err := verifyToken(tokenString)
		//if err != nil {
		//	return response.Unauthorized("Token không hợp lệ hoặc đã hết hạn", err)
		//}

		// Lưu thông tin user để các handler phía sau đọc qua ctx.Locals("user")
		//ctx.Locals("user", claims)

		return ctx.Next()
	}
}
