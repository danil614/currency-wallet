package config

import (
	"log/slog"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	HttpAddr     string
	GrpcAddr     string
	PostgresDSN  string
	JWTSecret    string
	TokenTTL     time.Duration
	RateCacheTTL time.Duration

	LogLevel slog.Level
}

// Load загружает переменные окружения из файла path.
func Load(path string) (*Config, error) {
	_ = godotenv.Load(path) // если файла нет

	cfg := &Config{
		HttpAddr:     getEnv("HTTP_ADDR", ":8080"),
		GrpcAddr:     getEnv("EXCHANGER_ADDR", "exchanger:50051"),
		PostgresDSN:  getEnv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/currency-wallet?sslmode=disable"),
		JWTSecret:    getEnv("JWT_SECRET", "secret"),
		TokenTTL:     mustParseDuration(getEnv("TOKEN_TTL", "15m")),
		RateCacheTTL: mustParseDuration(getEnv("RATE_CACHE_TTL", "30s")),
	}

	switch getEnv("LOG_LEVEL", "info") {
	case "debug":
		cfg.LogLevel = slog.LevelDebug
	case "warn":
		cfg.LogLevel = slog.LevelWarn
	case "error":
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

func mustParseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		panic(err)
	}
	return d
}
