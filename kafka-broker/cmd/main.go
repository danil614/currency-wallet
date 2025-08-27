package main

import (
	"context"
	"kafka-broker/broker/kafka"
	"kafka-broker/internal/config"
	"kafka-broker/internal/storage/mongo"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Загружаем конфигурацию
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load config", "error", err)
		os.Exit(1)
	}

	// Настраиваем логгер
	loggerOpts := &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, loggerOpts))
	slog.SetDefault(logger)

	logger.Info("Starting transaction service",
		"kafka_brokers", cfg.KafkaBrokers,
		"kafka_topic", cfg.KafkaTopic,
		"mongo_database", cfg.MongoDatabase)

	// Создаем контекст с отменой
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Подключаемся к MongoDB
	storage, err := mongo.NewMongoStorage(cfg.MongoURI, cfg.MongoDatabase, cfg.MongoCollection, logger)
	if err != nil {
		logger.Error("Failed to connect to MongoDB", "error", err)
		os.Exit(1)
	}
	defer func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		if err := storage.Close(shutdownCtx); err != nil {
			logger.Error("Failed to close MongoDB connection", "error", err)
		}
	}()

	// Создаем и запускаем Kafka consumer
	consumer := kafka.NewConsumer(
		cfg.KafkaBrokers,
		cfg.KafkaTopic,
		cfg.KafkaGroupID,
		storage,
		logger,
	)

	// Запускаем обработку
	err = consumer.Start(ctx)
	if err != nil {
		logger.Error("Failed to start consumer", "error", err)
	}

	// Обработка graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	logger.Info("Shutdown signal received")

	// Останавливаем consumer
	if err := consumer.Close(); err != nil {
		logger.Error("Failed to stop consumer", "error", err)
	}

	logger.Info("Service stopped successfully")
}
