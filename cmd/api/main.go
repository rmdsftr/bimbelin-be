package main

import (
	"bimbelin/internal/platform/config"
	"bimbelin/internal/platform/database"
	"bimbelin/internal/router"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	if err := run(); err != nil {
		slog.Error("aplikasi berhenti", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.NewPostgres(ctx, cfg.DB)
	if err != nil {
		return err
	}
	defer db.Close()

	rdb := database.NewRedis(ctx, cfg.Redis)
	if rdb != nil {
		defer rdb.Close()
	}

	router := router.New(db, rdb, cfg)
	server := NewServer(cfg.Server, router)

	return serve(ctx, server, cfg.Server.ShutdownTimeout)
}
