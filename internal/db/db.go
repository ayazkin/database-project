package db

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func Open(dsn string) *pgxpool.Pool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatalf("cannot parse DSN: %v", err)
	}

	cfg.MaxConns = 3
	cfg.MinConns = 2
	cfg.MaxConnLifetime = 30 * time.Minute

	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatalf("cannot create pool: %v", err)
	}

	if err := db.Ping(ctx); err != nil {
		log.Fatalf("cannot ping db: %v", err)
	}

	return db
}
