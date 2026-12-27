package pertemuan

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"bimbelin/internal/platform/database/sqlc"
)

const (
	pgForeignKeyViolation = "23503"
	pgCheckViolation      = "23514"
)

type Repository struct {
	db *pgxpool.Pool
	q  *sqlc.Queries
}

func NewRepository(db *pgxpool.Pool, q *sqlc.Queries) *Repository {
	return &Repository{
		db: db,
		q:  q,
	}
}

func (r *Repository) WithTx(ctx context.Context, name string, fn func(repository) error) error {
	return r.runTx(ctx, pgx.TxOptions{}, name, fn)
}

func (r *Repository) WithSnapshot(ctx context.Context, name string, fn func(repository) error) error {
	return r.runTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, name, fn)
}

func (r *Repository) runTx(ctx context.Context, opts pgx.TxOptions, name string, fn func(repository) error) error {
	tx, err := r.db.BeginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("mulai transaksi %s: %w", name, err)
	}
	defer tx.Rollback(ctx)

	if err := fn(&Repository{db: r.db, q: r.q.WithTx(tx)}); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit %s: %w", name, err)
	}
	return nil
}

func melanggarConstraint(err error, code, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code && pgErr.ConstraintName == constraint
}

func tanggalOpsional(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *t, Valid: true}
}

func jamDariMenit(menit int) pgtype.Time {
	return pgtype.Time{Microseconds: int64(menit) * 60_000_000, Valid: true}
}

func menitDariJam(jam pgtype.Time) int {
	return int(jam.Microseconds / 60_000_000)
}

func jadwalDari(tanggal pgtype.Date, jam pgtype.Time, durasi int16) JadwalPertemuan {
	return JadwalPertemuan{
		Tanggal:     tanggal.Time,
		MulaiMenit:  menitDariJam(jam),
		DurasiMenit: durasi,
	}
}

func teksAtauKosong(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
