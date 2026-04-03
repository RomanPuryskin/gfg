package database

import (
	"context"
	"fmt"

	"github.com/booking_service/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresPoolConnection(ctx context.Context, cfg *config.Postgres) (*pgxpool.Pool, error) {
	dsn := fmt.Sprintf("postgresql://%s:%s@%s:%v/%s?sslmode=%s&TimeZone=UTC", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name, cfg.SSLMode)

	connPool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed create pool conn: %w", err)
	}

	if err := connPool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to connect pool conn: %w", err)
	}

	return connPool, nil
}

func ClosePostgresPoolConnection(pool *pgxpool.Pool) {
	pool.Close()
}
