package response

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
)

// APIResponse là cấu trúc JSON thống nhất cho mọi phản hồi HTTP.
type APIResponse struct {
	Success bool         `json:"success"`
	Code    int          `json:"code"`
	Message string       `json:"message,omitempty"`
	Data    any          `json:"data,omitempty"`
	Error   *ErrorDetail `json:"error,omitempty"`
}

// ErrorDetail chứa thông tin lỗi chi tiết khi request thất bại.
type ErrorDetail struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// Meta gắn thông tin truy vết cho mỗi phản hồi.
type Meta struct {
	RequestID string `json:"requestId,omitempty"`
	Timestamp string `json:"timestamp"`
}

// JSON trả về phản hồi thành công dạng APIResponse.
func JSON(ctx fiber.Ctx, status int, data any, message string) error {
	if message == "" {
		message = http.StatusText(status)
	}
	return ctx.Status(status).JSON(APIResponse{
		Success: true,
		Code:    status,
		Message: message,
		Data:    data,
	})
}

// OK trả về phản hồi 200 OK.
func OK(ctx fiber.Ctx, data any, message ...string) error {
	msg := "OK"
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	return JSON(ctx, fiber.StatusOK, data, msg)
}

// Created trả về phản hồi 201 Created.
func Created(ctx fiber.Ctx, data any, message ...string) error {
	msg := "Created"
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	return JSON(ctx, fiber.StatusCreated, data, msg)
}

// Fail trả về phản hồi lỗi dạng APIResponse.
func Fail(ctx fiber.Ctx, status int, errType, message string, details any) error {
	if errType == "" {
		errType = defaultErrorType(status)
	}
	if message == "" {
		message = defaultErrorMessage(status)
	}
	return ctx.Status(status).JSON(APIResponse{
		Success: false,
		Code:    status,
		Error: &ErrorDetail{
			Type:    errType,
			Message: message,
			Details: details,
		},
	})
}
