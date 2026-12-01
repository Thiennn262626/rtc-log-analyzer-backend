package response

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"webrtc-log-analyzer/pkg/logger"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

// AppError represents a structured HTTP/domain error returned by handlers, middlewares, or services.
type AppError struct {
	StatusCode int
	Type       string
	Message    string
	Details    any
	Cause      error
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return e.Message + ": " + e.Cause.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Cause
}

func (e *AppError) WithDetails(details any) *AppError {
	e.Details = details
	return e
}

func NewAppError(status int, errType, message string, cause ...error) *AppError {
	var wrapped error
	if len(cause) > 0 {
		wrapped = cause[0]
	}
	return &AppError{
		StatusCode: status,
		Type:       errType,
		Message:    message,
		Cause:      wrapped,
	}
}

func BadRequest(message string, cause ...error) *AppError {
	return NewAppError(fiber.StatusBadRequest, "BAD_REQUEST", message, cause...)
}

func Unauthorized(message string, cause ...error) *AppError {
	return NewAppError(fiber.StatusUnauthorized, "UNAUTHORIZED", message, cause...)
}

func Forbidden(message string, cause ...error) *AppError {
	return NewAppError(fiber.StatusForbidden, "FORBIDDEN", message, cause...)
}

func NotFound(message string, cause ...error) *AppError {
	return NewAppError(fiber.StatusNotFound, "NOT_FOUND", message, cause...)
}

func Conflict(message string, cause ...error) *AppError {
	return NewAppError(fiber.StatusConflict, "CONFLICT", message, cause...)
}

func BadGateway(message string, cause ...error) *AppError {
	return NewAppError(fiber.StatusBadGateway, "BAD_GATEWAY", message, cause...)
}

func ServiceUnavailable(message string, cause ...error) *AppError {
	return NewAppError(fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", message, cause...)
}

func Internal(message string, cause ...error) *AppError {
	return NewAppError(fiber.StatusInternalServerError, "INTERNAL_ERROR", message, cause...)
}

// ErrorHandler is the centralized Fiber error handler converting any error into an APIResponse envelope.
func ErrorHandler(ctx fiber.Ctx, err error) error {
	status, errType, message, details := resolveError(err)

	reqID := requestid.FromContext(ctx)
	if status >= fiber.StatusInternalServerError {
		logger.Log.Error().
			Err(err).
			Int("status", status).
			Str("requestId", reqID).
			Str("method", ctx.Method()).
			Str("path", ctx.Path()).
			Msg("API internal/server error")
	} else {
		logger.Log.Warn().
			Err(err).
			Int("status", status).
			Str("requestId", reqID).
			Str("method", ctx.Method()).
			Str("path", ctx.Path()).
			Msg("API client error")
	}

	return Fail(ctx, status, errType, message, details)
}

func resolveError(err error) (status int, errType, message string, details any) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		st := appErr.StatusCode
		if st == 0 {
			st = fiber.StatusInternalServerError
		}
		return st, appErr.Type, appErr.Message, appErr.Details
	}

	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return fiberErr.Code, defaultErrorType(fiberErr.Code), fiberErr.Message, nil
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return fiber.StatusGatewayTimeout, "GATEWAY_TIMEOUT", "request timed out while processing", nil
	}
	if errors.Is(err, context.Canceled) {
		return 499, "CLIENT_CLOSED_REQUEST", "request was canceled", nil
	}

	msg := err.Error()
	switch {
	case strings.Contains(msg, "is required"),
		strings.Contains(msg, "unsupported groupBy"):
		return fiber.StatusBadRequest, "BAD_REQUEST", msg, nil
	case strings.Contains(msg, "does not exist"),
		strings.Contains(msg, "NoSuchKey"),
		strings.Contains(msg, "NoSuchBucket"):
		return fiber.StatusNotFound, "NOT_FOUND", msg, nil
	case strings.Contains(msg, "not configured"),
		strings.Contains(msg, "not connected"):
		return fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", msg, nil
	default:
		return fiber.StatusInternalServerError, "INTERNAL_ERROR", "internal server error", nil
	}
}

func defaultErrorType(status int) string {
	switch status {
	case fiber.StatusBadRequest:
		return "BAD_REQUEST"
	case fiber.StatusUnauthorized:
		return "UNAUTHORIZED"
	case fiber.StatusForbidden:
		return "FORBIDDEN"
	case fiber.StatusNotFound:
		return "NOT_FOUND"
	case fiber.StatusMethodNotAllowed:
		return "METHOD_NOT_ALLOWED"
	case fiber.StatusConflict:
		return "CONFLICT"
	case fiber.StatusRequestEntityTooLarge:
		return "PAYLOAD_TOO_LARGE"
	case fiber.StatusBadGateway:
		return "BAD_GATEWAY"
	case fiber.StatusServiceUnavailable:
		return "SERVICE_UNAVAILABLE"
	case fiber.StatusGatewayTimeout:
		return "GATEWAY_TIMEOUT"
	default:
		if status >= 400 && status < 500 {
			return "CLIENT_ERROR"
		}
		if status >= 500 {
			return "INTERNAL_ERROR"
		}
		return strings.ToUpper(strings.ReplaceAll(http.StatusText(status), " ", "_"))
	}
}
