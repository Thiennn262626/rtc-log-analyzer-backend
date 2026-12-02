package handler

import (
	"context"
	"strconv"
	"strings"
	"time"
	"webrtc-log-analyzer/internal/dto"
	"webrtc-log-analyzer/internal/repo"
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

func (h AnalyzerHandler) AnalyzeWebRTCLogFromS3(ctx fiber.Ctx) error {
	var req dto.AnalyzeS3Request
	if err := ctx.Bind().JSON(&req); err != nil {
		return response.BadRequest("Dữ liệu JSON không hợp lệ", err)
	}

	reqCtx, cancel := context.WithTimeout(ctx.Context(), 180*time.Second)
	defer cancel()

	res, err := h.analyzerService.AnalyzeS3(reqCtx, req)
	if err != nil {
		return err
	}
	return response.OK(ctx, res, "Analyzed S3 log successfully")
}

func (h AnalyzerHandler) ListHistory(ctx fiber.Ctx) error {
	limit, _ := strconv.ParseInt(strings.TrimSpace(ctx.Query("limit", "50")), 10, 64)

	reqCtx, cancel := context.WithTimeout(ctx.Context(), 10*time.Second)
	defer cancel()

	res, err := h.analyzerService.ListHistory(reqCtx, limit)
	if err != nil {
		return err
	}
	return response.OK(ctx, res, "Fetched analysis history successfully")
}

func (h AnalyzerHandler) QueryMetrics(ctx fiber.Ctx) error {
	limit, _ := strconv.Atoi(strings.TrimSpace(ctx.Query("limit", "0")))
	from, err := parseQueryTime(ctx.Query("from"))
	if err != nil {
		return response.BadRequest("Tham số 'from' không đúng định dạng thời gian (RFC3339 hoặc Unix ms)", err)
	}
	to, err := parseQueryTime(ctx.Query("to"))
	if err != nil {
		return response.BadRequest("Tham số 'to' không đúng định dạng thời gian (RFC3339 hoặc Unix ms)", err)
	}

	q := repo.IntervalQuery{
		SourceKey: ctx.Query("sourceKey"),
		PCID:      ctx.Query("pcid"),
		From:      from,
		To:        to,
		Limit:     limit,
	}

	reqCtx, cancel := context.WithTimeout(ctx.Context(), 30*time.Second)
	defer cancel()

	res, err := h.analyzerService.QueryMetrics(reqCtx, q, ctx.Query("resolution"))
	if err != nil {
		return err
	}
	return response.OK(ctx, res, "Queried interval metrics successfully")
}

func parseQueryTime(raw string) (*time.Time, error) {
	val := strings.TrimSpace(raw)
	if val == "" {
		return nil, nil
	}
	if ms, err := strconv.ParseInt(val, 10, 64); err == nil {
		t := time.UnixMilli(ms).UTC()
		return &t, nil
	}
	t, err := time.Parse(time.RFC3339, val)
	if err != nil {
		return nil, err
	}
	utc := t.UTC()
	return &utc, nil
}
