package aktivitas

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"bimbelin/internal/platform/database/sqlc"
)

type Repository struct {
	q *sqlc.Queries
}

func NewRepository(q *sqlc.Queries) *Repository {
	return &Repository{
		q: q,
	}
}

func (r *Repository) CreateLog(ctx context.Context, userID uuid.UUID, aktivitas string) error {
	id, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("buat id log aktivitas: %w", err)
	}

	err = r.q.CreateLogAktivitas(ctx, sqlc.CreateLogAktivitasParams{
		ID:        id,
		UserID:    userID,
		Aktivitas: aktivitas,
	})
	if err != nil {
		return fmt.Errorf("simpan log aktivitas: %w", err)
	}
	return nil
}

func (r *Repository) GetListLog(ctx context.Context, f LogFilter) ([]LogAktivitas, int64, error) {
	dari := waktuOpsional(f.Dari)
	sebelum := waktuOpsional(f.Sebelum)

	rows, err := r.q.ListLogAktivitas(ctx, sqlc.ListLogAktivitasParams{
		Dari:    dari,
		Sebelum: sebelum,
		Search:  f.Search,
		Lim:     f.Paging.Limit(),
		Off:     f.Paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil daftar log aktivitas: %w", err)
	}

	total, err := r.q.CountLogAktivitas(ctx, sqlc.CountLogAktivitasParams{
		Dari:    dari,
		Sebelum: sebelum,
		Search:  f.Search,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("hitung log aktivitas: %w", err)
	}

	list := make([]LogAktivitas, 0, len(rows))
	for _, row := range rows {
		list = append(list, toLogDomain(row))
	}
	return list, total, nil
}

func toLogDomain(row sqlc.ListLogAktivitasRow) LogAktivitas {
	l := LogAktivitas{
		ID:        row.ID,
		Aktivitas: row.Aktivitas,
		CreatedAt: row.CreatedAt.Time,
	}
	if row.UserID != nil && row.Nama != nil {
		l.User = &UserLog{UserID: *row.UserID, Nama: *row.Nama}
	}
	return l
}

func waktuOpsional(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}
