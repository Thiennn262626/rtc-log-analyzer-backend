package response

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

// APIResponse is the unified JSON envelope for all HTTP responses.
type APIResponse struct {
	Success bool         `json:"success"`
	Code    int          `json:"code"`
	Message string       `json:"message,omitempty"`
	Data    any          `json:"data,omitempty"`
	Error   *ErrorDetail `json:"error,omitempty"`
	Meta    Meta         `json:"meta"`
}

// ErrorDetail provides structured error information for failed requests.
type ErrorDetail struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// Meta attaches request tracing metadata to every response.
type Meta struct {
	RequestID string `json:"requestId,omitempty"`
	Timestamp string `json:"timestamp"`
}

func buildMeta(ctx fiber.Ctx) Meta {
	return Meta{
		RequestID: requestid.FromContext(ctx),
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

// JSON writes a success response wrapped in APIResponse.
func JSON(ctx fiber.Ctx, status int, data any, message string) error {
	if message == "" {
		message = http.StatusText(status)
	}
	return ctx.Status(status).JSON(APIResponse{
		Success: true,
		Code:    status,
		Message: message,
		Data:    data,
		Meta:    buildMeta(ctx),
	})
}

// OK writes a 200 OK enveloped response.
func OK(ctx fiber.Ctx, data any, message ...string) error {
	msg := "OK"
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	return JSON(ctx, fiber.StatusOK, data, msg)
}

// Created writes a 201 Created enveloped response.
func Created(ctx fiber.Ctx, data any, message ...string) error {
	msg := "Created"
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	return JSON(ctx, fiber.StatusCreated, data, msg)
}

// Fail writes an error response wrapped in APIResponse.
func Fail(ctx fiber.Ctx, status int, errType, message string, details any) error {
	if errType == "" {
		errType = defaultErrorType(status)
	}
	if message == "" {
		message = http.StatusText(status)
	}
	return ctx.Status(status).JSON(APIResponse{
		Success: false,
		Code:    status,
		Error: &ErrorDetail{
			Type:    errType,
			Message: message,
			Details: details,
		},
		Meta: buildMeta(ctx),
	})
}
