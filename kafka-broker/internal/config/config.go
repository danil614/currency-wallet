package config

import (
	"log/slog"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	// Kafka
	KafkaBrokers []string
	KafkaTopic   string
	KafkaGroupID string

	// MongoDB
	MongoURI        string
	MongoDatabase   string
	MongoCollection string

	// App
	LogLevel    slog.Level
	ServiceName string
}

// Load загружает конфигурацию из переменных окружения.
func Load() (*Config, error) {
	// Загружаем .env файл, если он существует
	_ = godotenv.Load()

	cfg := &Config{
		KafkaBrokers:    strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ","),
		KafkaTopic:      getEnv("KAFKA_TOPIC", "wallet-transfers"),
		KafkaGroupID:    getEnv("KAFKA_GROUP_ID", "wallet-monitor-group"),
		MongoURI:        getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDatabase:   getEnv("MONGO_DATABASE", "wallet_monitor"),
		MongoCollection: getEnv("MONGO_COLLECTION", "transfers"),
		ServiceName:     getEnv("SERVICE_NAME", "wallet-monitor"),
	}

	// Парсим уровень логирования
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
