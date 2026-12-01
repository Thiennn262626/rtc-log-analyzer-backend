package handler

import (
	"context"
	"fmt"
	"strings"
	"time"
	"webrtc-log-analyzer/internal/dto"
	"webrtc-log-analyzer/internal/service"

	"github.com/gofiber/fiber/v3"
)

type AnalyzerHandler struct {
	analyzerService service.AnalyzerService
}

func NewAnalyzerHandler(analyzerService service.AnalyzerService) AnalyzerHandler {
	return AnalyzerHandler{
		analyzerService: analyzerService,
	}
}

func (h AnalyzerHandler) ListLogs(ctx fiber.Ctx) error {
	reqCtx, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	res, err := h.analyzerService.ListLogs(reqCtx, ctx.Query("bucket"), ctx.Query("prefix"))
	if err != nil {
		return writeAnalyzerError(ctx, err)
	}
	return ctx.JSON(res)
}

func (h AnalyzerHandler) AnalyzeS3(ctx fiber.Ctx) error {
	var req dto.AnalyzeS3Request
	if err := ctx.Bind().JSON(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid JSON request body",
		})
	}

	reqCtx, cancel := context.WithTimeout(ctx.Context(), 90*time.Second)
	defer cancel()

	res, err := h.analyzerService.AnalyzeS3(reqCtx, req)
	if err != nil {
		return writeAnalyzerError(ctx, err)
	}
	return ctx.JSON(res)
}

func (h AnalyzerHandler) AnalyzeUpload(ctx fiber.Ctx) error {
	fh, err := ctx.FormFile("file")
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "multipart form field 'file' is required",
		})
	}

	file, err := fh.Open()
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fmt.Sprintf("open uploaded file: %v", err),
		})
	}
	defer file.Close()

	groupBy := strings.TrimSpace(ctx.FormValue("groupBy", ctx.Query("groupBy")))
	reqCtx, cancel := context.WithTimeout(ctx.Context(), 90*time.Second)
	defer cancel()

	res, err := h.analyzerService.AnalyzeReader(reqCtx, file, "upload://"+fh.Filename, groupBy)
	if err != nil {
		return writeAnalyzerError(ctx, err)
	}
	return ctx.JSON(res)
}

func writeAnalyzerError(ctx fiber.Ctx, err error) error {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "required"),
		strings.Contains(msg, "unsupported groupBy"):
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": msg})
	case strings.Contains(msg, "does not exist"),
		strings.Contains(msg, "NoSuchKey"):
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": msg})
	case strings.Contains(msg, "not configured"):
		return ctx.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": msg})
	default:
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": msg})
	}
}
