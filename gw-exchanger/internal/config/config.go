package config

import (
	"log/slog"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	GRPCPort string

	PGHost     string
	PGPort     string
	PGUser     string
	PGPassword string
	PGDB       string

	LogLevel slog.Level
}

// Load загружает переменные окружения из файла path.
func Load(path string) (*Config, error) {
	_ = godotenv.Load(path) // если файла нет

	cfg := &Config{
		GRPCPort:   getEnv("GRPC_PORT", "50051"),
		PGHost:     getEnv("PG_HOST", "127.0.0.1"),
		PGPort:     getEnv("PG_PORT", "5432"),
		PGUser:     getEnv("PG_USER", "postgres"),
		PGPassword: getEnv("PG_PASSWORD", "postgres"),
		PGDB:       getEnv("PG_DB", "currency-wallet"),
	}

	logLevel := getEnv("LOG_LEVEL", "INFO")
	switch strings.ToUpper(logLevel) {
	case "DEBUG":
		cfg.LogLevel = slog.LevelDebug
	case "INFO":
		cfg.LogLevel = slog.LevelInfo
	case "WARN":
		cfg.LogLevel = slog.LevelWarn
	case "ERROR":
		cfg.LogLevel = slog.LevelError
	default:
		cfg.LogLevel = slog.LevelInfo
	}

	return cfg, nil
}

func getEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}
