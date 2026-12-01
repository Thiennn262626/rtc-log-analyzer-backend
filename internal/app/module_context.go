package app

import (
	"webrtc-log-analyzer/internal/config"
	"webrtc-log-analyzer/internal/database"
	"webrtc-log-analyzer/pkg/s3"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

type ModuleContext struct {
	Config           *config.Config
	Mongodb          *database.MongoDB
	ClickHouseDriver driver.Conn
	S3               s3.S3Service
}

func NewModuleContext(cfg *config.Config, mongodb *database.MongoDB, clickhouseDriver driver.Conn, s3Client s3.S3Service) *ModuleContext {
	return &ModuleContext{
		Config:           cfg,
		Mongodb:          mongodb,
		ClickHouseDriver: clickhouseDriver,
		S3:               s3Client,
	}
}
