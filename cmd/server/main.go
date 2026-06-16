package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gv1don/subscriptions-service/internal/config"
	"github.com/gv1don/subscriptions-service/internal/server"
)

// @title Subscriptions Service API
// @version 1.0
// @description REST API for managing user subscriptions
// @host localhost:8080
// @BasePath /
func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	log := initLogger(cfg.LogLevel)
	log.Info("config loaded", "port", cfg.ServerPort)

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Error("failed to create connection pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := runMigrations(cfg.DatabaseURL); err != nil {
		log.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}
	log.Info("migrations applied")

	if cfg.RunSeed {
		if err := runSeed(pool); err != nil {
			log.Error("failed to apply seed", "error", err)
			os.Exit(1)
		}
		log.Info("seed data applied")
	}

	srv := server.New(cfg, log, pool)
	if err := srv.Start(context.Background()); err != nil {
		log.Error("server error", "error", err)
		os.Exit(1)
	}
}

func initLogger(level string) *slog.Logger {
	var l slog.Level
	switch level {
	case "debug":
		l = slog.LevelDebug
	case "info":
		l = slog.LevelInfo
	case "warn":
		l = slog.LevelWarn
	case "error":
		l = slog.LevelError
	default:
		l = slog.LevelInfo
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: l,
	}))
}

func runMigrations(databaseURL string) error {
	m, err := migrate.New("file://migrations", databaseURL)
	if err != nil {
		return err
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}
	return nil
}

func runSeed(pool *pgxpool.Pool) error {
	sql, err := os.ReadFile("migrations/seed.sql")
	if err != nil {
		return err
	}
	if _, err := pool.Exec(context.Background(), string(sql)); err != nil {
		return err
	}
	return nil
}
