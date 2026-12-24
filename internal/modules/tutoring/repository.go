package tutoring

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"bimbelin/internal/platform/database/sqlc"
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

func (r *Repository) TambahTutorMapel(ctx context.Context, mapelID int64, ids []uuid.UUID) (int64, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("mulai transaksi tambah pengajar mapel: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	aktif, err := q.CekMapelAktif(ctx, mapelID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrMapelTidakDitemukan
	}
	if err != nil {
		return 0, fmt.Errorf("cek mapel: %w", err)
	}
	if !aktif {
		return 0, ErrMapelNonaktif
	}

	valid, err := q.ListPengajarAktifByIDs(ctx, ids)
	if err != nil {
		return 0, fmt.Errorf("cek akun pengajar: %w", err)
	}
	ada := make(map[uuid.UUID]struct{}, len(valid))
	for _, id := range valid {
		ada[id] = struct{}{}
	}
	for _, id := range ids {
		if _, ok := ada[id]; !ok {
			return 0, &PengajarTidakValid{ID: id}
		}
	}

	ditambahkan, err := q.TambahTutorMapel(ctx, sqlc.TambahTutorMapelParams{
		UserIds: ids,
		MapelID: mapelID,
	})
	if err != nil {
		return 0, fmt.Errorf("tambah pengajar mapel: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit tambah pengajar mapel: %w", err)
	}
	return ditambahkan, nil
}

func (r *Repository) GetListTutorMapel(ctx context.Context, f TutorMapelFilter) ([]MapelTutor, int64, error) {
	rows, err := r.q.ListMapelTutor(ctx, sqlc.ListMapelTutorParams{
		IsActive: f.IsActive,
		MapelID:  f.MapelID,
		Search:   f.Search,
		Lim:      f.Paging.Limit(),
		Off:      f.Paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil daftar mapel: %w", err)
	}

	total, err := r.q.CountMapelTutor(ctx, sqlc.CountMapelTutorParams{
		IsActive: f.IsActive,
		MapelID:  f.MapelID,
		Search:   f.Search,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("hitung mapel: %w", err)
	}

	list := make([]MapelTutor, 0, len(rows))
	if len(rows) == 0 {
		return list, total, nil
	}

	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	pengajarRows, err := r.q.ListPengajarByMapel(ctx, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("ambil pengajar mapel: %w", err)
	}
	pengajar := make(map[int64][]Pengajar, len(rows))
	for _, p := range pengajarRows {
		pengajar[p.MapelID] = append(pengajar[p.MapelID], Pengajar{
			ID:        p.ID,
			NamaTutor: p.Nama,
		})
	}

	for _, row := range rows {
		tutors := pengajar[row.ID]
		if tutors == nil {
			tutors = []Pengajar{}
		}
		list = append(list, MapelTutor{
			ID:         row.ID,
			NamaMapel:  row.NamaMapel,
			IsActive:   row.IsActive,
			TotalTutor: len(tutors),
			Tutors:     tutors,
		})
	}
	return list, total, nil
}

func (r *Repository) HapusTutorMapel(ctx context.Context, mapelID int64, userID uuid.UUID) error {
	rows, err := r.q.HapusTutorMapel(ctx, sqlc.HapusTutorMapelParams{
		MapelID: mapelID,
		UserID:  userID,
	})
	if err != nil {
		return fmt.Errorf("hapus pengajar mapel: %w", err)
	}
	if rows == 0 {
		return ErrPengajarTidakTerdaftar
	}
	return nil
}
