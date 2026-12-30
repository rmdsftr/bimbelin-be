package pertemuan

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"bimbelin/internal/platform/database/sqlc"
)

func (r *Repository) LockCalonSiswa(ctx context.Context, mapelID int64, ids []uuid.UUID) ([]CalonSiswa, error) {
	rows, err := r.q.LockSiswaPertemuan(ctx, sqlc.LockSiswaPertemuanParams{
		MapelID: mapelID,
		Ids:     ids,
	})
	if err != nil {
		return nil, fmt.Errorf("ambil siswa: %w", err)
	}
	siswa := make([]CalonSiswa, 0, len(rows))
	for _, row := range rows {
		siswa = append(siswa, CalonSiswa{ID: row.ID, Nama: row.NamaSiswa, Aktif: row.IsActive, Tarif: row.Tarif})
	}
	return siswa, nil
}

func (r *Repository) ListSiswaDiajar(ctx context.Context, tutorID uuid.UUID, mapelID int64, ids []uuid.UUID) ([]uuid.UUID, error) {
	diajar, err := r.q.ListSiswaDiajar(ctx, sqlc.ListSiswaDiajarParams{
		TutorID: tutorID,
		MapelID: mapelID,
		Ids:     ids,
	})
	if err != nil {
		return nil, fmt.Errorf("ambil siswa yang diajar tutor: %w", err)
	}
	return diajar, nil
}

func (r *Repository) LockSiswaTerdaftar(ctx context.Context, pertemuanID uuid.UUID) ([]uuid.UUID, error) {
	ids, err := r.q.LockSiswaTerdaftarPertemuan(ctx, pertemuanID)
	if err != nil {
		return nil, fmt.Errorf("kunci siswa pertemuan: %w", err)
	}
	return ids, nil
}

func (r *Repository) CariBentrokSiswa(ctx context.Context, kecuali uuid.UUID, ids []uuid.UUID, j JadwalPertemuan) (BentrokJadwal, bool, error) {
	row, err := r.q.CariBentrokSiswa(ctx, sqlc.CariBentrokSiswaParams{
		Ids:          ids,
		Kecuali:      kecuali,
		Tanggal:      tanggalOpsional(&j.Tanggal),
		SelesaiMenit: int32(j.MulaiMenit + int(j.DurasiMenit)),
		MulaiMenit:   int32(j.MulaiMenit),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return BentrokJadwal{}, false, nil
	}
	if err != nil {
		return BentrokJadwal{}, false, fmt.Errorf("cek bentrok jadwal siswa: %w", err)
	}
	return BentrokJadwal{Nama: row.Nama, MulaiMenit: menitDariJam(row.JamMulai), DurasiMenit: row.DurasiMenit}, true, nil
}

func (r *Repository) ListSiswaID(ctx context.Context, pertemuanID uuid.UUID) ([]uuid.UUID, error) {
	ids, err := r.q.ListSiswaIDPertemuan(ctx, pertemuanID)
	if err != nil {
		return nil, fmt.Errorf("ambil siswa pertemuan: %w", err)
	}
	return ids, nil
}

func (r *Repository) ListSiswa(ctx context.Context, pertemuanID uuid.UUID) ([]DataSiswa, error) {
	rows, err := r.q.ListSiswaDetailPertemuan(ctx, pertemuanID)
	if err != nil {
		return nil, fmt.Errorf("ambil siswa pertemuan: %w", err)
	}
	siswa := make([]DataSiswa, 0, len(rows))
	for _, row := range rows {
		siswa = append(siswa, DataSiswa{
			ID:             row.ID,
			SiswaID:        row.SiswaID,
			Nama:           row.NamaSiswa,
			JenjangID:      row.JenjangID,
			Hadir:          row.IsHadir,
			DurasiTambahan: row.DurasiTambahan,
			Tarif:          row.Tarif,
			BiayaTambahan:  row.BiayaTambahan,
			Catatan:        row.Catatan,
		})
	}
	return siswa, nil
}

func (r *Repository) TambahSiswa(ctx context.Context, pertemuanID uuid.UUID, siswa []SiswaBaru) error {
	params := sqlc.CreatePertemuanSiswaParams{
		Ids:         make([]uuid.UUID, 0, len(siswa)),
		PertemuanID: pertemuanID,
		SiswaIds:    make([]uuid.UUID, 0, len(siswa)),
		Tarif:       make([]decimal.Decimal, 0, len(siswa)),
	}
	for _, s := range siswa {
		params.Ids = append(params.Ids, s.ID)
		params.SiswaIds = append(params.SiswaIds, s.SiswaID)
		params.Tarif = append(params.Tarif, s.Tarif)
	}
	if err := r.q.CreatePertemuanSiswa(ctx, params); err != nil {
		return fmt.Errorf("simpan siswa pertemuan: %w", err)
	}
	return nil
}

func (r *Repository) GetSiswaUntukUbah(ctx context.Context, pertemuanID, siswaID uuid.UUID) (SiswaUntukUbah, error) {
	row, err := r.q.GetPertemuanSiswaUntukUbah(ctx, sqlc.GetPertemuanSiswaUntukUbahParams{
		PertemuanID: pertemuanID,
		SiswaID:     siswaID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return SiswaUntukUbah{}, ErrSiswaTidakTerdaftar
	}
	if err != nil {
		return SiswaUntukUbah{}, fmt.Errorf("ambil siswa pertemuan: %w", err)
	}
	return SiswaUntukUbah{
		ID:            row.ID,
		Nama:          row.NamaSiswa,
		Tarif:         row.Tarif,
		Hadir:         row.IsHadir,
		BiayaTambahan: row.BiayaTambahan,
		Catatan:       row.Catatan,
		SudahDitagih:  row.SudahDitagih,
	}, nil
}

func (r *Repository) UbahSiswa(ctx context.Context, s SiswaUntukUbah, u UbahSiswa) error {
	err := r.q.UbahPertemuanSiswa(ctx, sqlc.UbahPertemuanSiswaParams{
		SetBiayaTambahan: u.SetBiayaTambahan,
		BiayaTambahan:    u.BiayaTambahan,
		SetCatatan:       u.SetCatatan,
		Catatan:          u.Catatan,
		ID:               s.ID,
	})
	if melanggarConstraint(err, pgCheckViolation, "pertemuan_siswa_tarif_biaya_check") {
		return &BiayaMelebihiTarif{Nama: s.Nama, Tarif: s.Tarif}
	}
	if err != nil {
		return fmt.Errorf("ubah siswa pertemuan: %w", err)
	}
	return nil
}

func (r *Repository) GetSiswaUntukHapus(ctx context.Context, pertemuanID, siswaID uuid.UUID) (SiswaUntukHapus, error) {
	row, err := r.q.GetPertemuanSiswaUntukHapus(ctx, sqlc.GetPertemuanSiswaUntukHapusParams{
		PertemuanID: pertemuanID,
		SiswaID:     siswaID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return SiswaUntukHapus{}, ErrSiswaTidakTerdaftar
	}
	if err != nil {
		return SiswaUntukHapus{}, fmt.Errorf("ambil siswa pertemuan: %w", err)
	}
	return SiswaUntukHapus{
		ID:           row.ID,
		Nama:         row.NamaSiswa,
		SudahDitagih: row.SudahDitagih,
		SudahDinilai: row.SudahDinilai,
		JumlahSiswa:  row.JumlahSiswa,
	}, nil
}

func (r *Repository) HapusSiswa(ctx context.Context, s SiswaUntukHapus) error {
	err := r.q.HapusPertemuanSiswa(ctx, s.ID)
	if melanggarConstraint(err, pgForeignKeyViolation, "tagihan_item_pertemuan_siswa_id_fkey") {
		return &SiswaSudahDitagih{Nama: s.Nama}
	}
	if err != nil {
		return fmt.Errorf("hapus siswa pertemuan: %w", err)
	}
	return nil
}
