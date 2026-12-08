package database

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// QueryTimeout bounds each database query made by a repository.
const QueryTimeout = 5 * time.Second

func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		log.Printf("Unable to parse DATABASE_URL: %v", err)
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Printf("Unable to create connection pool: %v", err)
		return nil, err
	}

	if err = pool.Ping(ctx); err != nil {
		pool.Close()
		log.Printf("Unable to ping database: %v", err)
		return nil, err
	}

	log.Println("Successfully connected to PostgreSQL database!")

	return pool, nil
}
