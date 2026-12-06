package config

import (
	"log/slog"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	HTTPAddr          string
	DatabaseURL       string
	TelemetryGRPCAddr string
	S3Endpoint        string
	S3AccessKey       string
	S3SecretKey       string
	S3Bucket          string
	S3UseSSL          bool
	OTLPEndpoint      string
	LogLevel          slog.Level
}

func Load() Config {
	useSSL, _ := strconv.ParseBool(getEnv("S3_USE_SSL", "false"))
	return Config{
		HTTPAddr:          getEnv("CORE_HTTP_ADDR", ":8080"),
		DatabaseURL:       getEnv("DATABASE_URL", "postgres://velotrack:velotrack@localhost:5432/velotrack?sslmode=disable"),
		TelemetryGRPCAddr: getEnv("TELEMETRY_GRPC_ADDR", "localhost:50051"),
		S3Endpoint:        getEnv("S3_ENDPOINT", "localhost:9000"),
		S3AccessKey:       getEnv("S3_ACCESS_KEY", "velotrack"),
		S3SecretKey:       getEnv("S3_SECRET_KEY", "velotrack123"),
		S3Bucket:          getEnv("S3_BUCKET", "gpx-uploads"),
		S3UseSSL:          useSSL,
		OTLPEndpoint:      getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", ""),
		LogLevel:          parseLevel(getEnv("LOG_LEVEL", "info")),
	}
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func parseLevel(raw string) slog.Level {
	switch strings.ToLower(raw) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
