package mongo

import (
	"context"
	"fmt"
	"go.mongodb.org/mongo-driver/v2/bson"
	"kafka-broker/internal/storage"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Storage struct {
	client     *mongo.Client
	database   *mongo.Database
	collection *mongo.Collection
	logger     *slog.Logger
}

// NewMongoStorage создает новое подключение к MongoDB
func NewMongoStorage(uri, dbName, collectionName string, logger *slog.Logger) (*Storage, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Проверяем подключение
	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	database := client.Database(dbName)
	collection := database.Collection(collectionName)

	// Создаем индекс для transaction_id для быстрого поиска
	indexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "transaction_id", Value: 1}},
		Options: options.Index().SetUnique(true),
	}

	_, err = collection.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		logger.Warn("failed to create index", "error", err)
	}

	logger.Info("connected to MongoDB",
		"database", dbName,
		"collection", collectionName)

	return &Storage{
		client:     client,
		database:   database,
		collection: collection,
		logger:     logger,
	}, nil
}

// SaveTransfer сохраняет перевод в базу данных
func (m *Storage) SaveTransfer(ctx context.Context, transfer *storage.Transfer) error {
	transfer.ProcessedAt = time.Now()

	result, err := m.collection.InsertOne(ctx, transfer)
	if err != nil {
		// Проверяем, не дубликат ли это
		if mongo.IsDuplicateKeyError(err) {
			m.logger.Warn("duplicate transfer",
				"transaction_id", transfer.TransactionID)
			return nil // Не считаем дубликат ошибкой
		}
		return fmt.Errorf("failed to insert transfer: %w", err)
	}

	m.logger.Debug("transfer saved",
		"id", result.InsertedID,
		"transaction_id", transfer.TransactionID,
		"amount", transfer.Amount)

	return nil
}

// Close закрывает соединение с MongoDB
func (m *Storage) Close(ctx context.Context) error {
	return m.client.Disconnect(ctx)
}
