package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"webrtc-log-analyzer/internal/utils"
)

type Config struct {
	Port string

	// Cấu hình S3
	S3Endpoint   string
	S3AccessKey  string
	S3SecretKey  string
	S3UseSSL     bool
	S3BucketName string

	// Cấu hình MongoDB
	MongoURI string
	MongoDB  string

	// Cấu hình ClickHouse
	ClickHouseHost     string
	ClickHousePort     string
	ClickHouseDatabase string
	ClickHouseUsername string
	ClickHousePassword string
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key := strings.TrimSpace(k)
		val := strings.Trim(strings.TrimSpace(v), `"'`)
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}

func LoadConfig() Config {
	loadDotEnv(".env")

	useSSL, _ := strconv.ParseBool(utils.GetEnv("MINIO_USE_SSL", utils.GetEnv("S3_USE_SSL", "false")))
	return Config{
		Port: utils.GetEnv("PORT", utils.GetEnv("APP_PORT", "8080")),

		S3Endpoint:   utils.GetEnv("MINIO_ENDPOINT", utils.GetEnv("S3_ENDPOINT", "localhost:9000")),
		S3AccessKey:  utils.GetEnv("MINIO_ROOT_USER", utils.GetEnv("S3_ACCESS_KEY", "adminminio")),
		S3SecretKey:  utils.GetEnv("MINIO_ROOT_PASSWORD", utils.GetEnv("S3_SECRET_KEY", "adminminio")),
		S3UseSSL:     useSSL,
		S3BucketName: utils.GetEnv("S3_BUCKET_NAME", "rtc-log"),

		MongoURI: utils.GetEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:  utils.GetEnv("MONGO_DATABASE", utils.GetEnv("MONGO_DB", "webrtc-log-analyzer")),

		ClickHouseHost:     utils.GetEnv("CLICKHOUSE_HOST", "localhost"),
		ClickHousePort:     utils.GetEnv("CLICKHOUSE_PORT", "9002"),
		ClickHouseDatabase: utils.GetEnv("CLICKHOUSE_DATABASE", "rtc_analytics"),
		ClickHouseUsername: utils.GetEnv("CLICKHOUSE_USERNAME", "default"),
		ClickHousePassword: utils.GetEnv("CLICKHOUSE_PASSWORD", "clickhouse123"),
	}
}
