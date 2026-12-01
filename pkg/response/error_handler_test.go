package response

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

func TestErrorHandlerMapsErrorsAndSanitizes500(t *testing.T) {
	app := fiber.New(fiber.Config{
		ErrorHandler: ErrorHandler,
	})
	app.Use(requestid.New())
	app.Use(recover.New())

	app.Get("/app-err", func(ctx fiber.Ctx) error {
		return NotFound("log file not found").WithDetails(map[string]string{"key": "a.log"})
	})
	app.Get("/timeout", func(ctx fiber.Ctx) error {
		return context.DeadlineExceeded
	})
	app.Get("/internal", func(ctx fiber.Ctx) error {
		return errors.New("secret database connection string leaked")
	})
	app.Get("/panic", func(ctx fiber.Ctx) error {
		panic("boom")
	})

	// 1. AppError with details
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/app-err", nil))
	if err != nil || resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got err=%v resp=%v", err, resp)
	}
	var out APIResponse
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if out.Success || out.Error == nil || out.Error.Type != "NOT_FOUND" || out.Error.Details == nil || out.Meta.RequestID == "" {
		t.Fatalf("unexpected 404 body: %+v", out)
	}

	// 2. DeadlineExceeded -> 504
	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/timeout", nil))
	if err != nil || resp.StatusCode != http.StatusGatewayTimeout {
		t.Fatalf("expected 504, got err=%v resp=%v", err, resp)
	}

	// 3. Unknown error -> 500 without leaking raw internal error string
	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/internal", nil))
	if err != nil || resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500, got err=%v resp=%v", err, resp)
	}
	out = APIResponse{}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if out.Error == nil || out.Error.Message != "internal server error" {
		t.Fatalf("expected sanitized 500 message, got %+v", out.Error)
	}

	// 4. Panic recovered -> 500 wrapped JSON
	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/panic", nil))
	if err != nil || resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 on panic, got err=%v resp=%v", err, resp)
	}
}
