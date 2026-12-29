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

func (r *Repository) LockCalonTutor(ctx context.Context, mapelID int64, ids []uuid.UUID) ([]CalonTutor, error) {
	rows, err := r.q.LockTutorPertemuan(ctx, sqlc.LockTutorPertemuanParams{
		MapelID: mapelID,
		Ids:     ids,
	})
	if err != nil {
		return nil, fmt.Errorf("ambil tutor: %w", err)
	}
	tutor := make([]CalonTutor, 0, len(rows))
	for _, row := range rows {
		tutor = append(tutor, CalonTutor{ID: row.ID, Nama: row.Nama})
	}
	return tutor, nil
}

func (r *Repository) LockTutorTerdaftar(ctx context.Context, pertemuanID uuid.UUID) ([]uuid.UUID, error) {
	ids, err := r.q.LockTutorTerdaftarPertemuan(ctx, pertemuanID)
	if err != nil {
		return nil, fmt.Errorf("kunci tutor pertemuan: %w", err)
	}
	return ids, nil
}

func (r *Repository) CariBentrokTutor(ctx context.Context, kecuali uuid.UUID, ids []uuid.UUID, j JadwalPertemuan) (BentrokJadwal, bool, error) {
	row, err := r.q.CariBentrokTutor(ctx, sqlc.CariBentrokTutorParams{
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
		return BentrokJadwal{}, false, fmt.Errorf("cek bentrok jadwal tutor: %w", err)
	}
	return BentrokJadwal{Nama: row.Nama, MulaiMenit: menitDariJam(row.JamMulai), DurasiMenit: row.DurasiMenit}, true, nil
}

func (r *Repository) ListTutorID(ctx context.Context, pertemuanID uuid.UUID) ([]uuid.UUID, error) {
	ids, err := r.q.ListTutorIDPertemuan(ctx, pertemuanID)
	if err != nil {
		return nil, fmt.Errorf("ambil tutor pertemuan: %w", err)
	}
	return ids, nil
}

func (r *Repository) ListTutor(ctx context.Context, pertemuanID uuid.UUID) ([]DataTutor, error) {
	rows, err := r.q.ListTutorDetailPertemuan(ctx, pertemuanID)
	if err != nil {
		return nil, fmt.Errorf("ambil tutor pertemuan: %w", err)
	}
	tutor := make([]DataTutor, 0, len(rows))
	for _, row := range rows {
		tutor = append(tutor, DataTutor{
			ID:            row.ID,
			TutorID:       row.TutorID,
			Nama:          row.Nama,
			Honor:         row.Honor,
			HonorTambahan: row.HonorTambahan,
			TotalHonor:    row.TotalHonor,
		})
	}
	return tutor, nil
}

func (r *Repository) JumlahHonor(ctx context.Context, pertemuanID uuid.UUID) (decimal.Decimal, error) {
	jumlah, err := r.q.JumlahHonorPertemuan(ctx, pertemuanID)
	if err != nil {
		return decimal.Zero, fmt.Errorf("jumlah honor pertemuan: %w", err)
	}
	return jumlah, nil
}

func (r *Repository) TambahTutor(ctx context.Context, pertemuanID uuid.UUID, tutor []TutorBaru) error {
	params := sqlc.CreatePertemuanTutorParams{
		Ids:         make([]uuid.UUID, 0, len(tutor)),
		PertemuanID: pertemuanID,
		TutorIds:    make([]uuid.UUID, 0, len(tutor)),
		Honor:       make([]decimal.Decimal, 0, len(tutor)),
		HonorTerisi: make([]bool, 0, len(tutor)),
	}
	for _, t := range tutor {
		params.Ids = append(params.Ids, t.ID)
		params.TutorIds = append(params.TutorIds, t.TutorID)
		honor := decimal.Zero
		if t.Honor != nil {
			honor = *t.Honor
		}
		params.Honor = append(params.Honor, honor)
		params.HonorTerisi = append(params.HonorTerisi, t.Honor != nil)
	}
	if err := r.q.CreatePertemuanTutor(ctx, params); err != nil {
		return fmt.Errorf("simpan tutor pertemuan: %w", err)
	}
	return nil
}

func (r *Repository) GetTutorUntukUbah(ctx context.Context, pertemuanID, tutorID uuid.UUID) (TutorUntukUbah, error) {
	row, err := r.q.GetPertemuanTutorUntukUbah(ctx, sqlc.GetPertemuanTutorUntukUbahParams{
		PertemuanID: pertemuanID,
		TutorID:     tutorID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return TutorUntukUbah{}, ErrTutorTidakTerdaftar
	}
	if err != nil {
		return TutorUntukUbah{}, fmt.Errorf("ambil tutor pertemuan: %w", err)
	}
	return TutorUntukUbah{
		ID:             row.ID,
		Nama:           row.Nama,
		Honor:          row.Honor,
		HonorTambahan:  row.HonorTambahan,
		TotalHonorLain: row.TotalHonorLain,
		TotalPertemuan: row.TotalPertemuan,
		SudahDiproses:  row.SudahDiproses,
	}, nil
}

func (r *Repository) UbahTutor(ctx context.Context, t TutorUntukUbah, u UbahTutor) error {
	err := r.q.UbahPertemuanTutor(ctx, sqlc.UbahPertemuanTutorParams{
		SetHonor:         u.SetHonor,
		Honor:            u.Honor,
		SetHonorTambahan: u.SetHonorTambahan,
		HonorTambahan:    u.HonorTambahan,
		ID:               t.ID,
	})
	if melanggarConstraint(err, pgCheckViolation, "pertemuan_tutor_total_honor_check") {
		return &TotalHonorMinus{Nama: t.Nama}
	}
	if err != nil {
		return fmt.Errorf("ubah honor tutor: %w", err)
	}
	return nil
}

func (r *Repository) GetTutorUntukHapus(ctx context.Context, pertemuanID, tutorID uuid.UUID) (TutorUntukHapus, error) {
	row, err := r.q.GetPertemuanTutorUntukHapus(ctx, sqlc.GetPertemuanTutorUntukHapusParams{
		PertemuanID: pertemuanID,
		TutorID:     tutorID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return TutorUntukHapus{}, ErrTutorTidakTerdaftar
	}
	if err != nil {
		return TutorUntukHapus{}, fmt.Errorf("ambil tutor pertemuan: %w", err)
	}
	return TutorUntukHapus{
		ID:            row.ID,
		Nama:          row.Nama,
		SudahDiproses: row.SudahDiproses,
		SudahMenilai:  row.SudahMenilai,
		JumlahTutor:   row.JumlahTutor,
	}, nil
}

func (r *Repository) HapusPenilaianTutor(ctx context.Context, pertemuanID, tutorID uuid.UUID) error {
	if err := r.q.HapusPenilaianTutorPertemuan(ctx, sqlc.HapusPenilaianTutorPertemuanParams{
		PertemuanID: pertemuanID,
		TutorID:     tutorID,
	}); err != nil {
		return fmt.Errorf("hapus penilaian kosong tutor: %w", err)
	}
	return nil
}

func (r *Repository) HapusTutor(ctx context.Context, t TutorUntukHapus) error {
	err := r.q.HapusPertemuanTutor(ctx, t.ID)
	if melanggarConstraint(err, pgForeignKeyViolation, "honor_item_pertemuan_tutor_id_fkey") {
		return &HonorTutorSudahDiproses{Nama: t.Nama}
	}
	if err != nil {
		return fmt.Errorf("hapus tutor pertemuan: %w", err)
	}
	return nil
}
