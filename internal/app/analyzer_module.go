package app

import (
	"context"
	"time"
	"webrtc-log-analyzer/internal/handler"
	"webrtc-log-analyzer/internal/repo"
	"webrtc-log-analyzer/internal/routes"
	routes_v1 "webrtc-log-analyzer/internal/routes/v1"
	"webrtc-log-analyzer/internal/service"
	"webrtc-log-analyzer/pkg/logger"
)

type AnalyzerModule struct {
	routes routes.Route
}

// NewAnalyzerModule khởi tạo module phân tích log và đảm bảo schema/index cho MongoDB, ClickHouse.
func NewAnalyzerModule(ctx *ModuleContext) *AnalyzerModule {
	var analysisRepo repo.AnalysisLogRepo
	if ctx.Mongodb != nil && ctx.Mongodb.Database != nil {
		analysisRepo = repo.NewMongoAnalysisLogRepo(ctx.Mongodb.Database)
		idxCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := analysisRepo.EnsureIndexes(idxCtx); err != nil {
			logger.Log.Warn().Err(err).Msg("⚠️ Không tạo được index MongoDB cho analysis_logs")
		}
		cancel()
	}

	var intervalRepo repo.IntervalMetricRepo
	if ctx.ClickHouseDriver != nil {
		intervalRepo = repo.NewClickHouseIntervalRepo(ctx.ClickHouseDriver)
		schemaCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if err := intervalRepo.EnsureSchema(schemaCtx); err != nil {
			logger.Log.Warn().Err(err).Msg("⚠️ Không tạo được bảng interval_metrics trong ClickHouse")
			intervalRepo = nil
		}
		cancel()
	}

	analyzerService := service.NewAnalyzerService(ctx.S3, ctx.Config.S3BucketName, analysisRepo, intervalRepo)
	analyzerHandler := handler.NewAnalyzerHandler(analyzerService)
	analyzerRoutes := routes_v1.NewAnalyzerRoutes(analyzerHandler)
	return &AnalyzerModule{routes: analyzerRoutes}
}

func (m *AnalyzerModule) Routes() routes.Route {
	return m.routes
}
