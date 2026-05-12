package db

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	if err := ensureUserUsernameColumn(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}

func ensureUserUsernameColumn(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		ALTER TABLE users
		ADD COLUMN IF NOT EXISTS username TEXT NOT NULL DEFAULT ''
	`)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			return nil
		}
		return fmt.Errorf("ensure users.username column: %w", err)
	}

	_, err = pool.Exec(ctx, `
		UPDATE users
		SET username = split_part(email, '@', 1)
		WHERE username = ''
	`)
	if err != nil {
		return fmt.Errorf("backfill users.username: %w", err)
	}

	return nil
}

func CheckConnectivity(ctx context.Context, databaseURL string) error {
	pool, err := NewPool(ctx, databaseURL)
	if err != nil {
		return err
	}
	pool.Close()
	return nil
}
