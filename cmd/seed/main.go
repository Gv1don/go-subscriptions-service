package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gv1don/subscriptions-service/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	sql, err := os.ReadFile("migrations/seed.sql")
	if err != nil {
		slog.Error("failed to read seed.sql", "error", err)
		os.Exit(1)
	}

	if _, err := pool.Exec(context.Background(), string(sql)); err != nil {
		slog.Error("failed to apply seed", "error", err)
		os.Exit(1)
	}

	fmt.Println("seed data applied successfully")
}
