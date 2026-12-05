package database

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(databaseURL string) (*pgxpool.Pool, error) {
	ctx := context.Background()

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
