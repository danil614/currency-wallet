package storage

import (
	"context"
)

// Storage интерфейс для работы с хранилищем
type Storage interface {
	SaveTransfer(ctx context.Context, transfer *Transfer) error
	Close(ctx context.Context) error
}
