package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"bimbelin/internal/modules/users"
	"bimbelin/internal/platform/config"
	"bimbelin/internal/platform/database"
	"bimbelin/internal/platform/database/sqlc"
	"bimbelin/internal/sources/storage"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "owner:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	owner, err := config.LoadOwner()
	if err != nil {
		return err
	}

	pool, err := database.NewPostgres(ctx, cfg.DB)
	if err != nil {
		return err
	}
	defer pool.Close()

	svc := users.NewService(users.NewRepository(pool, sqlc.New(pool), storage.NewR2(cfg.Cloudflare)), nil, nil)
	email, err := svc.CreateFirstOwner(ctx, users.NewOwner{
		Nama:     owner.Name,
		Email:    owner.Email,
		Password: owner.Password,
	})
	if err != nil {
		return err
	}

	fmt.Println("akun owner berhasil dibuat:", email)
	return nil
}
