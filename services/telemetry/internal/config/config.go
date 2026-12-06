package config

import (
	"log/slog"
	"os"
	"strings"
)

type Config struct {
	ListenAddr   string
	OTLPEndpoint string
	LogLevel     slog.Level
}

func Load() Config {
	return Config{
		ListenAddr:   getEnv("TELEMETRY_LISTEN_ADDR", ":50051"),
		OTLPEndpoint: getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", ""),
		LogLevel:     parseLevel(getEnv("LOG_LEVEL", "info")),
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
