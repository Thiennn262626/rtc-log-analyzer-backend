package app

import (
	"webrtc-log-analyzer/internal/config"
	"webrtc-log-analyzer/internal/database"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

type ModuleContext struct {
	Config           *config.Config
	Mongodb          *database.MongoDB
	ClickHouseDriver driver.Conn
}

func NewModuleContext(Config *config.Config, Mongodb *database.MongoDB, ClickHouseDriver driver.Conn) *ModuleContext {
	return &ModuleContext{
		Config:           Config,
		Mongodb:          Mongodb,
		ClickHouseDriver: ClickHouseDriver,
	}
}
