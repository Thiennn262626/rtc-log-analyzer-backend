package app

import (
	"webrtc-log-analyzer/internal/handler"
	"webrtc-log-analyzer/internal/repo"
	"webrtc-log-analyzer/internal/routes"
	routes_v1 "webrtc-log-analyzer/internal/routes/v1"
	"webrtc-log-analyzer/internal/service"
)

type UserModule struct {
	routes routes.Route
}

func NewUserModule(ctx *ModuleContext) *UserModule {
	userRepo := repo.NewMongoUserRepository(ctx.Mongodb.Database)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)
	userRoutes := routes_v1.NewUserRoutes(userHandler)
	return &UserModule{routes: userRoutes}
}

func (m *UserModule) Routes() routes.Route {
	return m.routes
}
