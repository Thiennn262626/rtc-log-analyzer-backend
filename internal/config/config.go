package config

import (
	"strconv"
	"webrtc-log-analyzer/internal/utils"
)

type Config struct {
	Port string

	// S3 config
	S3Endpoint  string
	S3AccessKey string
	S3SecretKey string
	S3UseSSL    bool

	//mongo
	MongoURI string
	MongoDB  string

	//clickhouse
	ClickHouseHost     string
	ClickHousePort     string
	ClickHouseDatabase string
	ClickHouseUsername string
	ClickHousePassword string
}

func LoadConfig() Config {
	useSSL, _ := strconv.ParseBool(utils.GetEnv("MINIO_USE_SSL", "false"))
	return Config{
		Port: utils.GetEnv("PORT", "8080"),

		//
		S3Endpoint:  utils.GetEnv("MINIO_ENDPOINT", "localhost:9000"),
		S3AccessKey: utils.GetEnv("MINIO_ROOT_USER", "adminminio"),
		S3SecretKey: utils.GetEnv("MINIO_ROOT_PASSWORD", "adminminio"),
		S3UseSSL:    useSSL,

		//
		MongoURI: utils.GetEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:  utils.GetEnv("MONGO_DB", "webrtc-log-analyzer"),

		//
		ClickHouseHost:     utils.GetEnv("CLICKHOUSE_HOST", "localhost"),
		ClickHousePort:     utils.GetEnv("CLICKHOUSE_PORT", "9000"),
		ClickHouseDatabase: utils.GetEnv("CLICKHOUSE_DATABASE", ""),
		ClickHouseUsername: utils.GetEnv("CLICKHOUSE_USERNAME", "adminclickhouse"),
		ClickHousePassword: utils.GetEnv("CLICKHOUSE_PASSWORD", "adminclickhouse"),
	}
}
