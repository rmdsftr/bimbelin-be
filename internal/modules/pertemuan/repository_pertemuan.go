package pertemuan

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"bimbelin/internal/platform/database/sqlc"
)

func (r *Repository) GetMapel(ctx context.Context, id int64) (MapelPertemuan, error) {
	row, err := r.q.GetMapelUntukPertemuan(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return MapelPertemuan{}, ErrMapelTidakDitemukan
	}
	if err != nil {
		return MapelPertemuan{}, fmt.Errorf("ambil mapel: %w", err)
	}
	return MapelPertemuan{Nama: row.NamaMapel, Aktif: row.IsActive}, nil
}

func (r *Repository) CreatePertemuan(ctx context.Context, p PertemuanBaru) (PertemuanTersimpan, error) {
	row, err := r.q.CreatePertemuan(ctx, sqlc.CreatePertemuanParams{
		ID:             p.ID,
		MapelID:        p.MapelID,
		Tanggal:        tanggalOpsional(&p.Tanggal),
		JamMulai:       jamDariMenit(p.MulaiMenit),
		DurasiMenit:    p.DurasiMenit,
		Lokasi:         p.Lokasi,
		Catatan:        p.Catatan,
		CreatedBy:      p.CreatedBy,
		TotalPertemuan: p.TotalPertemuan,
		BagiHasilTutor: p.BagiHasilTutor,
	})
	if err != nil {
		return PertemuanTersimpan{}, fmt.Errorf("simpan pertemuan: %w", err)
	}
	if err := r.TambahSiswa(ctx, p.ID, p.Siswa); err != nil {
		return PertemuanTersimpan{}, err
	}
	if err := r.TambahTutor(ctx, p.ID, p.Tutor); err != nil {
		return PertemuanTersimpan{}, err
	}
	return PertemuanTersimpan{
		Status:         string(row.Status),
		BagiHasilOwner: row.BagiHasilOwner,
		CreatedAt:      row.CreatedAt.Time,
	}, nil
}

func (r *Repository) GetListPertemuan(ctx context.Context, f PertemuanFilter) ([]RingkasanPertemuan, int64, error) {
	dari := tanggalOpsional(f.TanggalDari)
	sampai := tanggalOpsional(f.TanggalSampai)

	rows, err := r.q.ListPertemuan(ctx, sqlc.ListPertemuanParams{
		TanggalDari:   dari,
		TanggalSampai: sampai,
		Status:        f.Status,
		MapelID:       f.MapelID,
		HonorKosong:   f.HonorKosong,
		Search:        f.Search,
		UrutanAsc:     f.UrutanAsc,
		Lim:           f.Paging.Limit(),
		Off:           f.Paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil daftar pertemuan: %w", err)
	}

	total, err := r.q.CountPertemuan(ctx, sqlc.CountPertemuanParams{
		TanggalDari:   dari,
		TanggalSampai: sampai,
		Status:        f.Status,
		MapelID:       f.MapelID,
		HonorKosong:   f.HonorKosong,
		Search:        f.Search,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("hitung pertemuan: %w", err)
	}
	if len(rows) == 0 {
		return nil, total, nil
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	tutorRows, err := r.q.ListTutorByPertemuan(ctx, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("ambil tutor pertemuan: %w", err)
	}
	tutor := make(map[uuid.UUID][]Peserta, len(rows))
	for _, row := range tutorRows {
		tutor[row.PertemuanID] = append(tutor[row.PertemuanID], Peserta{ID: row.ID, Nama: row.Nama})
	}

	siswaRows, err := r.q.ListSiswaByPertemuan(ctx, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("ambil siswa pertemuan: %w", err)
	}
	siswa := make(map[uuid.UUID][]Peserta, len(rows))
	for _, row := range siswaRows {
		siswa[row.PertemuanID] = append(siswa[row.PertemuanID], Peserta{ID: row.ID, Nama: row.NamaSiswa})
	}

	list := make([]RingkasanPertemuan, 0, len(rows))
	for _, row := range rows {
		list = append(list, RingkasanPertemuan{
			JadwalPertemuan: jadwalDari(row.Tanggal, row.JamMulai, row.DurasiMenit),
			ID:              row.ID,
			MapelID:         row.MapelID,
			NamaMapel:       row.NamaMapel,
			Status:          string(row.Status),
			Lokasi:          teksAtauKosong(row.Lokasi),
			Catatan:         row.Catatan,
			Tutor:           tutor[row.ID],
			Siswa:           siswa[row.ID],
		})
	}
	return list, total, nil
}

func (r *Repository) GetDetailPertemuan(ctx context.Context, id uuid.UUID) (DataDetail, error) {
	row, err := r.q.GetPertemuan(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return DataDetail{}, ErrPertemuanTidakDitemukan
	}
	if err != nil {
		return DataDetail{}, fmt.Errorf("ambil pertemuan: %w", err)
	}

	siswa, err := r.ListSiswa(ctx, id)
	if err != nil {
		return DataDetail{}, err
	}
	tutor, err := r.ListTutor(ctx, id)
	if err != nil {
		return DataDetail{}, err
	}
	materi, err := r.ListMateri(ctx, id)
	if err != nil {
		return DataDetail{}, err
	}
	progres, err := r.GetProgres(ctx, id)
	if err != nil {
		return DataDetail{}, err
	}
	dokumentasi, err := r.ListDokumentasi(ctx, id)
	if err != nil {
		return DataDetail{}, err
	}

	return DataDetail{
		Pertemuan: DataPertemuan{
			JadwalPertemuan: jadwalDari(row.Tanggal, row.JamMulai, row.DurasiMenit),
			ID:              row.ID,
			MapelID:         row.MapelID,
			NamaMapel:       row.NamaMapel,
			Status:          string(row.Status),
			Lokasi:          teksAtauKosong(row.Lokasi),
			Catatan:         row.Catatan,
			TotalPertemuan:  row.TotalPertemuan,
			BagiHasilTutor:  row.BagiHasilTutor,
			BagiHasilOwner:  row.BagiHasilOwner,
			CreatedBy:       row.CreatedBy,
			NamaPembuat:     teksAtauKosong(row.NamaPembuat),
			UpdatedAt:       row.UpdatedAt.Time,
		},
		Progres:     progres,
		Siswa:       siswa,
		Tutor:       tutor,
		Materi:      materi,
		Dokumentasi: dokumentasi,
	}, nil
}

func (r *Repository) GetPertemuanEmail(ctx context.Context, id uuid.UUID) (PertemuanEmail, error) {
	row, err := r.q.GetPertemuan(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return PertemuanEmail{}, ErrPertemuanTidakDitemukan
	}
	if err != nil {
		return PertemuanEmail{}, fmt.Errorf("ambil pertemuan untuk email: %w", err)
	}

	siswa, err := r.q.ListNicknameSiswaPertemuan(ctx, id)
	if err != nil {
		return PertemuanEmail{}, fmt.Errorf("ambil nickname siswa pertemuan: %w", err)
	}

	rows, err := r.q.ListPenerimaEmailPertemuan(ctx, id)
	if err != nil {
		return PertemuanEmail{}, fmt.Errorf("ambil penerima email pertemuan: %w", err)
	}
	tutor := make([]PenerimaEmail, 0, len(rows))
	for _, t := range rows {
		tutor = append(tutor, PenerimaEmail{ID: t.ID, Nickname: t.Nickname, Email: t.Email, Role: string(t.Role)})
	}

	return PertemuanEmail{
		JadwalPertemuan: jadwalDari(row.Tanggal, row.JamMulai, row.DurasiMenit),
		ID:              row.ID,
		NamaMapel:       row.NamaMapel,
		Lokasi:          teksAtauKosong(row.Lokasi),
		Siswa:           siswa,
		Tutor:           tutor,
	}, nil
}

func (r *Repository) LockPertemuan(ctx context.Context, id uuid.UUID) (PertemuanTerkunci, error) {
	row, err := r.q.LockPertemuanUntukUbah(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return PertemuanTerkunci{}, ErrPertemuanTidakDitemukan
	}
	if err != nil {
		return PertemuanTerkunci{}, fmt.Errorf("kunci pertemuan: %w", err)
	}
	return PertemuanTerkunci{
		JadwalPertemuan: jadwalDari(row.Tanggal, row.JamMulai, row.DurasiMenit),
		MapelID:         row.MapelID,
		Status:          string(row.Status),
		TotalPertemuan:  row.TotalPertemuan,
		Catatan:         row.Catatan,
	}, nil
}

func (r *Repository) GetProgres(ctx context.Context, id uuid.UUID) (DataProgres, error) {
	row, err := r.q.GetProgresPertemuan(ctx, id)
	if err != nil {
		return DataProgres{}, fmt.Errorf("ambil progres pertemuan: %w", err)
	}
	progres := DataProgres{
		AdaMateri:         row.AdaMateri,
		TotalPenilaian:    row.TotalPenilaian,
		SudahKomponen:     row.SudahKomponen,
		SudahDinilai:      row.SudahDinilai,
		JumlahDokumentasi: row.JumlahDokumentasi,
	}
	if row.AbsensiAt.Valid {
		progres.AbsensiAt = &row.AbsensiAt.Time
	}
	return progres, nil
}

func (r *Repository) CariKeuangan(ctx context.Context, id uuid.UUID) (KeuanganPertemuan, error) {
	row, err := r.q.CariKeuanganPertemuan(ctx, id)
	if err != nil {
		return KeuanganPertemuan{}, fmt.Errorf("cek keuangan pertemuan: %w", err)
	}
	return KeuanganPertemuan{SiswaDitagih: row.SiswaDitagih, TutorHonorDiproses: row.TutorHonorDiproses}, nil
}

func (r *Repository) CariSiswaDinilai(ctx context.Context, id uuid.UUID) (string, error) {
	nama, err := r.q.CariSiswaDinilaiPertemuan(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("cek penilaian pertemuan: %w", err)
	}
	return nama, nil
}

func (r *Repository) HapusPertemuan(ctx context.Context, id uuid.UUID) error {
	if err := r.q.HapusPertemuan(ctx, id); err != nil {
		return fmt.Errorf("hapus pertemuan: %w", err)
	}
	return nil
}

func (r *Repository) UbahPertemuan(ctx context.Context, j JadwalPertemuan, u UbahPertemuan) error {
	err := r.q.UbahPertemuan(ctx, sqlc.UbahPertemuanParams{
		Tanggal:     tanggalOpsional(&j.Tanggal),
		JamMulai:    jamDariMenit(j.MulaiMenit),
		DurasiMenit: j.DurasiMenit,
		Lokasi:      u.Lokasi,
		SetCatatan:  u.SetCatatan,
		Catatan:     u.Catatan,
		ID:          u.PertemuanID,
	})
	if err != nil {
		return fmt.Errorf("ubah pertemuan: %w", err)
	}
	return nil
}

func (r *Repository) UbahStatus(ctx context.Context, id uuid.UUID, status string) error {
	if err := r.q.UbahStatusPertemuan(ctx, sqlc.UbahStatusPertemuanParams{Status: sqlc.StatusPertemuanEnum(status), ID: id}); err != nil {
		return fmt.Errorf("ubah status pertemuan: %w", err)
	}
	return nil
}

func (r *Repository) FinalkanPenilaian(ctx context.Context, id uuid.UUID) error {
	if err := r.q.FinalkanPenilaianPertemuan(ctx, id); err != nil {
		return fmt.Errorf("finalkan penilaian pertemuan: %w", err)
	}
	return nil
}

func (r *Repository) HitungRingkasan(ctx context.Context, id uuid.UUID) error {
	if err := r.q.HitungRingkasanPertemuan(ctx, id); err != nil {
		return fmt.Errorf("hitung ringkasan pertemuan: %w", err)
	}
	return nil
}
