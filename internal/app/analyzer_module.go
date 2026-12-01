package app

import (
	"webrtc-log-analyzer/internal/handler"
	"webrtc-log-analyzer/internal/routes"
	routes_v1 "webrtc-log-analyzer/internal/routes/v1"
	"webrtc-log-analyzer/internal/service"
)

type AnalyzerModule struct {
	routes routes.Route
}

func NewAnalyzerModule(ctx *ModuleContext) *AnalyzerModule {
	analyzerService := service.NewAnalyzerService(ctx.S3, ctx.Config.S3BucketName)
	analyzerHandler := handler.NewAnalyzerHandler(analyzerService)
	analyzerRoutes := routes_v1.NewAnalyzerRoutes(analyzerHandler)
	return &AnalyzerModule{routes: analyzerRoutes}
}

func (m *AnalyzerModule) Routes() routes.Route {
	return m.routes
}
