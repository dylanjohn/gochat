package main

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	historyLimit = 50
	dbTimeout    = 5 * time.Second
)

type Store struct {
	pool *pgxpool.Pool
}

func newStore(ctx context.Context, url string) (*Store, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}

	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS messages (
			id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			body       TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`)
	if err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) save(ctx context.Context, body string) error {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	_, err := s.pool.Exec(ctx, `INSERT INTO messages (body) VALUES ($1)`, body)
	return err
}

// recent returns the last historyLimit messages, oldest first.
func (s *Store) recent(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	rows, err := s.pool.Query(ctx, `
		SELECT body FROM (
			SELECT id, body FROM messages ORDER BY id DESC LIMIT $1
		) AS latest
		ORDER BY id`, historyLimit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
