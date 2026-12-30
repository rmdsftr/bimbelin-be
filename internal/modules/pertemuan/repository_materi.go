package pertemuan

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"bimbelin/internal/platform/database/sqlc"
)

func (r *Repository) LockPertemuanUntukMateri(ctx context.Context, id uuid.UUID) (mapelID int64, status string, err error) {
	row, err := r.q.LockPertemuanUntukMateri(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, "", ErrPertemuanTidakDitemukan
	}
	if err != nil {
		return 0, "", fmt.Errorf("kunci pertemuan: %w", err)
	}
	return row.MapelID, string(row.Status), nil
}

func (r *Repository) ListCalonMateri(ctx context.Context, pertemuanID uuid.UUID, mapelID int64, ids []int64) ([]CalonMateri, error) {
	rows, err := r.q.ListMateriUntukPertemuan(ctx, sqlc.ListMateriUntukPertemuanParams{
		PertemuanID: pertemuanID,
		Ids:         ids,
		MapelID:     mapelID,
	})
	if err != nil {
		return nil, fmt.Errorf("ambil materi: %w", err)
	}
	materi := make([]CalonMateri, 0, len(rows))
	for _, row := range rows {
		materi = append(materi, CalonMateri{ID: row.ID, Topik: row.Topik, Aktif: row.IsActive, SudahTerpasang: row.SudahTerpasang})
	}
	return materi, nil
}

func (r *Repository) CariMateriDipakaiPenilaian(ctx context.Context, pertemuanID uuid.UUID, kecuali []int64) (string, bool, error) {
	topik, err := r.q.MateriDipakaiPenilaianPertemuan(ctx, sqlc.MateriDipakaiPenilaianPertemuanParams{
		PertemuanID: pertemuanID,
		MateriIds:   append([]int64{}, kecuali...),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("cek materi dipakai penilaian: %w", err)
	}
	return topik, true, nil
}

func (r *Repository) BuatMateri(ctx context.Context, mapelID int64, m MateriBaru) (MateriDibuat, error) {
	id, err := r.q.CreateMateri(ctx, sqlc.CreateMateriParams{
		MapelID:   mapelID,
		JenjangID: m.JenjangID,
		Topik:     m.Topik,
		Deskripsi: m.Deskripsi,
	})
	if melanggarConstraint(err, "23505", "materi_mapel_jenjang_topik_lower_key") {
		return MateriDibuat{}, &MateriSudahAda{Topik: m.Topik}
	}
	if melanggarConstraint(err, "23503", "materi_jenjang_id_fkey") {
		return MateriDibuat{}, ErrJenjangTidakDitemukan
	}
	if err != nil {
		return MateriDibuat{}, fmt.Errorf("buat materi baru: %w", err)
	}

	row, err := r.q.GetMateri(ctx, id)
	if err != nil {
		return MateriDibuat{}, fmt.Errorf("ambil materi baru: %w", err)
	}
	return MateriDibuat{
		ID:          id,
		Topik:       row.Topik,
		NamaMapel:   row.NamaMapel,
		NamaJenjang: row.NamaJenjang,
	}, nil
}

func (r *Repository) GantiMateri(ctx context.Context, pertemuanID uuid.UUID, mapelID int64, ids []int64) error {
	if err := r.q.HapusMateriPertemuan(ctx, pertemuanID); err != nil {
		return fmt.Errorf("hapus materi pertemuan lama: %w", err)
	}
	if len(ids) == 0 {
		return nil
	}

	urutan := make([]int16, 0, len(ids))
	for i := range ids {
		urutan = append(urutan, int16(i+1))
	}
	if err := r.q.TambahMateriPertemuan(ctx, sqlc.TambahMateriPertemuanParams{
		PertemuanID: pertemuanID,
		MateriIds:   ids,
		MapelID:     mapelID,
		Urutan:      urutan,
	}); err != nil {
		return fmt.Errorf("simpan materi pertemuan: %w", err)
	}
	return nil
}

func (r *Repository) ListMateri(ctx context.Context, pertemuanID uuid.UUID) ([]DataMateri, error) {
	rows, err := r.q.ListMateriDetailPertemuan(ctx, pertemuanID)
	if err != nil {
		return nil, fmt.Errorf("ambil materi pertemuan: %w", err)
	}
	materi := make([]DataMateri, 0, len(rows))
	for _, row := range rows {
		materi = append(materi, DataMateri{MateriID: row.MateriID, Topik: row.Topik, Deskripsi: row.Deskripsi, Urutan: row.Urutan})
	}
	return materi, nil
}
