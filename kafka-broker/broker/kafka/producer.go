package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
)

// TransferMessage структура сообщения для Kafka
type TransferMessage struct {
	TransactionID string    `json:"transaction_id"`
	FromWallet    string    `json:"from_wallet"`
	ToWallet      string    `json:"to_wallet"`
	Amount        float64   `json:"amount"`
	Currency      string    `json:"currency"`
	Type          string    `json:"type"` // DEPOSIT, WITHDRAW, TRANSFER
	Timestamp     time.Time `json:"timestamp"`
}

type Producer struct {
	writer *kafka.Writer
	logger *slog.Logger
}

// NewProducer создает нового producer'а для отправки сообщений в Kafka
func NewProducer(brokers []string, topic string, logger *slog.Logger) *Producer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		BatchSize:    100,
		BatchTimeout: 10 * time.Millisecond,
		RequiredAcks: kafka.RequireOne,
		Compression:  kafka.Snappy,
	}

	logger.Info("Kafka producer created",
		"brokers", brokers,
		"topic", topic)

	return &Producer{
		writer: writer,
		logger: logger,
	}
}

// SendTransfer отправляет информацию о переводе в Kafka
func (p *Producer) SendTransfer(ctx context.Context, transfer *TransferMessage) error {
	// Сериализуем сообщение в JSON
	value, err := json.Marshal(transfer)
	if err != nil {
		return fmt.Errorf("failed to marshal transfer: %w", err)
	}

	// Создаем сообщение для Kafka
	msg := kafka.Message{
		Key:   []byte(transfer.TransactionID),
		Value: value,
		Headers: []kafka.Header{
			{Key: "type", Value: []byte(transfer.Type)},
			{Key: "currency", Value: []byte(transfer.Currency)},
			{Key: "timestamp", Value: []byte(time.Now().Format(time.RFC3339))},
		},
	}

	// Отправляем сообщение
	err = p.writer.WriteMessages(ctx, msg)
	if err != nil {
		return fmt.Errorf("failed to send message to Kafka: %w", err)
	}

	p.logger.Debug("Transfer sent to Kafka",
		"transaction_id", transfer.TransactionID,
		"amount", transfer.Amount,
		"type", transfer.Type)

	return nil
}

// Close закрывает producer
func (p *Producer) Close() error {
	return p.writer.Close()
}
