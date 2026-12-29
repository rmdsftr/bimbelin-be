package main

import (
	"bimbelin/internal/modules/reminder"
	"bimbelin/internal/platform/config"
	"bimbelin/internal/platform/database"
	"bimbelin/internal/platform/database/sqlc"
	"bimbelin/internal/router"
	"bimbelin/internal/sources/mailer"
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

	email := mailer.NewResend(cfg.Email)
	defer email.Tutup(cfg.Server.ShutdownTimeout)

	if cfg.Server.Mode == "production" {
		reminderSvc := reminder.NewService(reminder.NewRepository(sqlc.New(db)), email)
		selesai := reminder.NewScheduler(reminderSvc).Mulai(ctx)
		defer func() {
			stop()
			<-selesai
		}()
	}

	router := router.New(db, rdb, cfg, email)
	server := NewServer(cfg.Server, router)

	return serve(ctx, server, cfg.Server.ShutdownTimeout)
}
