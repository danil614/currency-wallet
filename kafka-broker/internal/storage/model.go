package storage

import "time"

// Transfer представляет денежный перевод
type Transfer struct {
	ID            string    `bson:"_id,omitempty" json:"id"`
	TransactionID string    `bson:"transaction_id" json:"transaction_id"`
	FromWallet    string    `bson:"from_wallet" json:"from_wallet"`
	ToWallet      string    `bson:"to_wallet" json:"to_wallet"`
	Amount        float64   `bson:"amount" json:"amount"`
	Currency      string    `bson:"currency" json:"currency"`
	Timestamp     time.Time `bson:"timestamp" json:"timestamp"`
	Type          string    `bson:"type" json:"type"`
	ProcessedAt   time.Time `bson:"processed_at" json:"processed_at"`
}
