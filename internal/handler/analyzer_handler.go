package handler

import (
	"context"
	"strings"
	"time"
	"webrtc-log-analyzer/internal/dto"
	"webrtc-log-analyzer/internal/service"
	"webrtc-log-analyzer/pkg/response"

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
		return err
	}
	return response.OK(ctx, res, "Listed log files successfully")
}

func (h AnalyzerHandler) AnalyzeS3(ctx fiber.Ctx) error {
	var req dto.AnalyzeS3Request
	if err := ctx.Bind().JSON(&req); err != nil {
		return response.BadRequest("invalid JSON request body", err)
	}

	reqCtx, cancel := context.WithTimeout(ctx.Context(), 90*time.Second)
	defer cancel()

	res, err := h.analyzerService.AnalyzeS3(reqCtx, req)
	if err != nil {
		return err
	}
	return response.OK(ctx, res, "Analyzed S3 log successfully")
}

func (h AnalyzerHandler) AnalyzeUpload(ctx fiber.Ctx) error {
	fh, err := ctx.FormFile("file")
	if err != nil {
		return response.BadRequest("multipart form field 'file' is required", err)
	}

	file, err := fh.Open()
	if err != nil {
		return response.BadRequest("failed to open uploaded file", err)
	}
	defer file.Close()

	groupBy := strings.TrimSpace(ctx.FormValue("groupBy", ctx.Query("groupBy")))
	reqCtx, cancel := context.WithTimeout(ctx.Context(), 90*time.Second)
	defer cancel()

	res, err := h.analyzerService.AnalyzeReader(reqCtx, file, "upload://"+fh.Filename, groupBy)
	if err != nil {
		return err
	}
	return response.OK(ctx, res, "Analyzed uploaded log successfully")
}
