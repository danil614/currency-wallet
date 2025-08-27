package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"kafka-broker/internal/storage"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader  *kafka.Reader
	storage storage.Storage
	logger  *slog.Logger
}

// NewConsumer создает нового consumer'а Kafka
func NewConsumer(brokers []string, topic, groupID string, storage storage.Storage, logger *slog.Logger) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		Topic:          topic,
		GroupID:        groupID,
		MinBytes:       10e3, // 10KB
		MaxBytes:       10e6, // 10MB
		CommitInterval: time.Second,
		StartOffset:    kafka.FirstOffset,
		Logger:         kafka.LoggerFunc(logger.Debug),
		ErrorLogger:    kafka.LoggerFunc(logger.Error),
	})

	logger.Info("Kafka consumer created",
		"brokers", brokers,
		"topic", topic,
		"group_id", groupID)

	return &Consumer{
		reader:  reader,
		storage: storage,
		logger:  logger,
	}
}

// Start запускает обработку сообщений
func (c *Consumer) Start(ctx context.Context) error {
	c.logger.Info("starting Kafka consumer")

	for {
		select {
		case <-ctx.Done():
			c.logger.Info("stopping consumer due to context cancellation")
			return ctx.Err()
		default:
			msg, err := c.reader.FetchMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				c.logger.Error("failed to fetch message", "error", err)
				continue
			}

			// Обрабатываем сообщение
			if err := c.processMessage(ctx, msg); err != nil {
				c.logger.Error("failed to process message",
					"error", err,
					"partition", msg.Partition,
					"offset", msg.Offset)
				// Продолжаем работу даже при ошибке обработки
				continue
			}

			// Подтверждаем обработку сообщения
			if err := c.reader.CommitMessages(ctx, msg); err != nil {
				c.logger.Error("failed to commit message",
					"error", err,
					"partition", msg.Partition,
					"offset", msg.Offset)
			}
		}
	}
}

// processMessage обрабатывает одно сообщение
func (c *Consumer) processMessage(ctx context.Context, msg kafka.Message) error {
	startTime := time.Now()

	// Парсим сообщение
	var transferMsg TransferMessage
	if err := json.Unmarshal(msg.Value, &transferMsg); err != nil {
		return fmt.Errorf("failed to unmarshal message: %w", err)
	}

	// Проверяем, что сумма больше 30000
	if transferMsg.Amount < 30000 {
		c.logger.Debug("skipping transfer with amount less than 30000",
			"transaction_id", transferMsg.TransactionID,
			"amount", transferMsg.Amount)
		return nil
	}

	// Создаем объект для сохранения
	transfer := &storage.Transfer{
		TransactionID: transferMsg.TransactionID,
		FromWallet:    transferMsg.FromWallet,
		ToWallet:      transferMsg.ToWallet,
		Amount:        transferMsg.Amount,
		Currency:      transferMsg.Currency,
		Type:          transferMsg.Type,
		Timestamp:     transferMsg.Timestamp,
	}

	// Сохраняем в MongoDB
	if err := c.storage.SaveTransfer(ctx, transfer); err != nil {
		return fmt.Errorf("failed to save transfer: %w", err)
	}

	processingTime := time.Since(startTime)
	c.logger.Info("Large transaction processed",
		"transaction_id", transferMsg.TransactionID,
		"type", transferMsg.Type,
		"amount", transferMsg.Amount,
		"currency", transferMsg.Currency,
		"processing_time_ms", processingTime.Milliseconds())

	return nil
}

// Close останавливает consumer
func (c *Consumer) Close() error {
	c.logger.Info("closing Kafka consumer")

	if err := c.reader.Close(); err != nil {
		return fmt.Errorf("failed to close Kafka reader: %w", err)
	}

	return nil
}
