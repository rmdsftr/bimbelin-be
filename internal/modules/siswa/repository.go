package siswa

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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

func (r *Repository) CreateSiswa(ctx context.Context, s NewSiswa) (Siswa, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Siswa{}, fmt.Errorf("mulai transaksi simpan siswa: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	rentang, err := q.GetRentangKelasJenjang(ctx, s.JenjangID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Siswa{}, ErrJenjangTidakDitemukan
	}
	if err != nil {
		return Siswa{}, fmt.Errorf("ambil rentang kelas jenjang: %w", err)
	}
	if rentang.KelasMin != nil && rentang.KelasMax != nil && (s.Kelas < *rentang.KelasMin || s.Kelas > *rentang.KelasMax) {
		return Siswa{}, &KelasDiLuarRentang{
			NamaJenjang: rentang.NamaJenjang,
			Min:         *rentang.KelasMin,
			Max:         *rentang.KelasMax,
		}
	}

	row, err := q.CreateSiswa(ctx, sqlc.CreateSiswaParams{
		ID:        uuid.New(),
		Nisn:      s.NISN,
		NamaSiswa: s.NamaSiswa,
		JenjangID: s.JenjangID,
		Kelas:     s.Kelas,
		Sekolah:   s.Sekolah,
		NamaWali:  s.NamaWali,
		NoHpWali:  s.NoHpWali,
		EmailWali: s.EmailWali,
		Alamat:    s.Alamat,
		Catatan:   s.Catatan,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" && pgErr.ConstraintName == "siswa_nisn_key" {
			return Siswa{}, ErrNISNSudahTerdaftar
		}
		if pgErr.Code == "23503" && pgErr.ConstraintName == "siswa_jenjang_id_fkey" {
			return Siswa{}, ErrJenjangTidakDitemukan
		}
	}
	if err != nil {
		return Siswa{}, fmt.Errorf("simpan siswa baru: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return Siswa{}, fmt.Errorf("commit simpan siswa: %w", err)
	}
	return toSiswa(sqlc.GetSiswaRow(row)), nil
}

func (r *Repository) GetSiswa(ctx context.Context, id uuid.UUID) (Siswa, error) {
	row, err := r.q.GetSiswa(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Siswa{}, ErrSiswaTidakDitemukan
	}
	if err != nil {
		return Siswa{}, fmt.Errorf("ambil detail siswa: %w", err)
	}
	return toSiswa(row), nil
}

func toSiswa(row sqlc.GetSiswaRow) Siswa {
	return Siswa{
		ID:          row.ID,
		NISN:        row.Nisn,
		NamaSiswa:   row.NamaSiswa,
		JenjangID:   row.JenjangID,
		NamaJenjang: row.NamaJenjang,
		Kelas:       row.Kelas,
		Sekolah:     row.Sekolah,
		NamaWali:    row.NamaWali,
		NoHpWali:    row.NoHpWali,
		EmailWali:   row.EmailWali,
		Alamat:      row.Alamat,
		Catatan:     row.Catatan,
		IsActive:    row.IsActive,
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}
}

func (r *Repository) ListSekolah(ctx context.Context, search *string) ([]string, error) {
	list, err := r.q.ListSekolah(ctx, search)
	if err != nil {
		return nil, fmt.Errorf("ambil daftar sekolah: %w", err)
	}
	return list, nil
}

func (r *Repository) GetListSiswa(ctx context.Context, f SiswaFilter) ([]SiswaListItem, int64, error) {
	rows, err := r.q.ListSiswa(ctx, sqlc.ListSiswaParams{
		Search:   f.Search,
		IsActive: f.IsActive,
		Jenjang:  f.Jenjang,
		Lim:      f.Paging.Limit(),
		Off:      f.Paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil daftar siswa: %w", err)
	}

	total, err := r.q.CountSiswa(ctx, sqlc.CountSiswaParams{
		Search:   f.Search,
		IsActive: f.IsActive,
		Jenjang:  f.Jenjang,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("hitung siswa: %w", err)
	}

	list := make([]SiswaListItem, 0, len(rows))
	for _, row := range rows {
		status := "nonaktif"
		if row.IsActive {
			status = "aktif"
		}
		list = append(list, SiswaListItem{
			ID:          row.ID,
			NamaSiswa:   row.NamaSiswa,
			NamaJenjang: row.NamaJenjang,
			Kelas:       row.Kelas,
			Sekolah:     row.Sekolah,
			Status:      status,
		})
	}
	return list, total, nil
}

func (r *Repository) GetRingkasan(ctx context.Context) (RingkasanSiswa, error) {
	row, err := r.q.RingkasanSiswa(ctx)
	if err != nil {
		return RingkasanSiswa{}, fmt.Errorf("ambil ringkasan siswa: %w", err)
	}
	return RingkasanSiswa{
		TotalSiswa:      row.TotalSiswa,
		TotalSiswaAktif: row.TotalSiswaAktif,
		TotalSekolah:    row.TotalSekolah,
	}, nil
}
