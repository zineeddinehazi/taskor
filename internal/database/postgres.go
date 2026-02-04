package database

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(databaseURL string) (*pgxpool.Pool, error) {
	ctx := context.Background()
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		log.Println("Unable to parse database URL")
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		log.Println("Unable to create connection pool")
		return nil, err
	}
	err = pool.Ping(ctx)
	if err != nil {
		log.Println("Unable to ping database")
		pool.Close()
		return nil, err
	}
	log.Println("Successfully connected to PostgreSQL database")
	return pool, nil
}
