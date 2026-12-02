package routes_v1

import (
	"webrtc-log-analyzer/internal/handler"

	"github.com/gofiber/fiber/v3"
)

type AnalyzerRoutes struct {
	handler *handler.AnalyzerHandler
}

func NewAnalyzerRoutes(handler handler.AnalyzerHandler) *AnalyzerRoutes {
	return &AnalyzerRoutes{
		handler: &handler,
	}
}

func (r *AnalyzerRoutes) Register(v1 fiber.Router) {
	analyzerGroup := v1.Group("/analyzer")
	{
		analyzerGroup.Get("/logs", r.handler.ListLogs)
		analyzerGroup.Post("/s3", r.handler.AnalyzeWebRTCLogFromS3)
		analyzerGroup.Get("/history", r.handler.ListHistory)
		analyzerGroup.Get("/metrics", r.handler.QueryMetrics)
	}
}
