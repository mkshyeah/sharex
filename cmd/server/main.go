package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"sharex/internal/config"
	"sharex/internal/handler"
	"sharex/internal/repository"
	"sharex/internal/service"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		log.Error("load config", "err", err)
		os.Exit(1)
	}

	pool, err := pgxpool.New(context.Background(), cfg.Database.DSN)
	if err != nil {
		log.Error("connect db", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		log.Error("ping db", "err", err)
		os.Exit(1)
	}
	log.Info("database connected")

	if err := runMigrations(cfg.Database.DSN, log); err != nil {
		log.Error("migrations failed", "err", err)
		os.Exit(1)
	}

	ollamaURL := os.Getenv("OLLAMA_URL")
	if ollamaURL == "" {
		ollamaURL = "http://ollama:11434"
	}
	ollamaModel := os.Getenv("OLLAMA_MODEL")
	if ollamaModel == "" {
		ollamaModel = "llama3.2"
	}

	repos := repository.NewRepositories(pool)
	services := service.NewServices(repos, cfg.JWT.Secret, ollamaURL, ollamaModel)
	h := handler.New(services, log)

	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Info("server started", "addr", addr)
	if err := http.ListenAndServe(addr, h.Routes()); err != nil {
		log.Error("server error", "err", err)
		os.Exit(1)
	}
}

func runMigrations(dsn string, log *slog.Logger) error {
	m, err := migrate.New("file://migrations", dsn)
	if err != nil {
		return fmt.Errorf("migrate.New: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate.Up: %w", err)
	}
	log.Info("migrations applied")
	return nil
}
