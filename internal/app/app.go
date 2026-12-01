package app

import (
	"webrtc-log-analyzer/internal/config"
	"webrtc-log-analyzer/internal/routes"
)

type Module interface {
	Routes() routes.Route
}
type Application struct {
	cfg     *config.Config
	modules []Module
}

func NewApp() *Application {
	//
}
