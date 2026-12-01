package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 10
	cfg.MinConns = 1
	cfg.MaxConnLifetime = time.Hour

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}

	pingContext, cancel := context.WithTimeout(ctx, time.Second*10)
	defer cancel()

	err = pool.Ping(pingContext)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("Failed to reach database: %w", err)
	}

	return pool, nil
}
