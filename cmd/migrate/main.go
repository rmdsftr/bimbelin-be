package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"bimbelin/internal/platform/config"
	"bimbelin/internal/platform/database"
)

const migrationsDir = "db/migrations"

const usage = `pemakaian: go run ./cmd/migrate <perintah>

perintah:
  up      jalankan semua migrasi yang belum diterapkan
  down    batalkan satu migrasi terakhir
  status  tampilkan status setiap migrasi`

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := run(ctx, os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cmd string) error {
	switch cmd {
	case "up", "down", "status":
	default:
		return fmt.Errorf("perintah %q tidak dikenal\n\n%s", cmd, usage)
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	cfg.DB.QueryTimeout = 0

	pool, err := database.NewPostgres(ctx, cfg.DB)
	if err != nil {
		return err
	}
	defer pool.Close()

	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()

	provider, err := goose.NewProvider(goose.DialectPostgres, db, os.DirFS(migrationsDir))
	if err != nil {
		return fmt.Errorf("baca migrasi di %s: %w", migrationsDir, err)
	}

	switch cmd {
	case "up":
		return up(ctx, provider)
	case "down":
		return down(ctx, provider)
	default:
		return status(ctx, provider)
	}
}

func up(ctx context.Context, p *goose.Provider) error {
	results, err := p.Up(ctx)
	if err != nil {
		var partial *goose.PartialError
		if errors.As(err, &partial) {
			for _, r := range partial.Applied {
				fmt.Println(r)
			}
		}
		return err
	}
	if len(results) == 0 {
		fmt.Println("tidak ada migrasi baru")
	}
	for _, r := range results {
		fmt.Println(r)
	}
	return nil
}

func down(ctx context.Context, p *goose.Provider) error {
	result, err := p.Down(ctx)
	if errors.Is(err, goose.ErrNoNextVersion) {
		fmt.Println("tidak ada migrasi yang bisa dibatalkan")
		return nil
	}
	if err != nil {
		return err
	}
	fmt.Println(result)
	return nil
}

func status(ctx context.Context, p *goose.Provider) error {
	statuses, err := p.Status(ctx)
	if err != nil {
		return err
	}
	for _, s := range statuses {
		applied := "-"
		if s.State == goose.StateApplied {
			applied = s.AppliedAt.Local().Format("2006-01-02 15:04:05")
		}
		fmt.Printf("%-8s  %-19s  %s\n", s.State, applied, s.Source.Path)
	}
	return nil
}
