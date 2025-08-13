package postgres

import (
	"context"
	"errors"
	"fmt"
	"gw-exchanger/internal/storages"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgStorage struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) storages.RatesStorage {
	return &pgStorage{pool: pool}
}

func (p *pgStorage) GetRate(from, to string) (float32, error) {
	const q = `SELECT rate FROM exchange_rates
               WHERE from_currency=$1 AND to_currency=$2 LIMIT 1`
	var rate float32
	err := p.pool.QueryRow(context.Background(), q, from, to).Scan(&rate)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("rate %s->%s not found", from, to)
	}
	return rate, err
}

func (p *pgStorage) GetAllRates() (map[string]float32, error) {
	const q = `SELECT from_currency, to_currency, rate FROM exchange_rates`
	rows, err := p.pool.Query(context.Background(), q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rates := make(map[string]float32)
	for rows.Next() {
		var from, to string
		var rate float32
		if err := rows.Scan(&from, &to, &rate); err != nil {
			return nil, err
		}
		key := fmt.Sprintf("%s_%s", from, to)
		rates[key] = rate
	}
	return rates, nil
}
