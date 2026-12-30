package dashboard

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

func (r *Repository) GetRingkasan(ctx context.Context, p Periode, tutorID *uuid.UUID) (Ringkasan, error) {
	row, err := r.q.DashboardRingkasan(ctx, sqlc.DashboardRingkasanParams{
		HariIni:        tanggalPg(p.HariIni),
		AwalBulan:      tanggalPg(p.AwalBulan),
		AwalBulanDepan: tanggalPg(p.AwalBulanDepan),
		TutorID:        tutorID,
	})
	if err != nil {
		return Ringkasan{}, fmt.Errorf("ambil ringkasan dashboard: %w", err)
	}
	return Ringkasan(row), nil
}

func (r *Repository) GetJadwal(ctx context.Context, hariIni time.Time, maksMendatang int32, tutorID *uuid.UUID) (Jadwal, error) {
	rows, err := r.q.DashboardJadwal(ctx, sqlc.DashboardJadwalParams{
		HariIni:       tanggalPg(hariIni),
		TutorID:       tutorID,
		MaksMendatang: maksMendatang,
	})
	if err != nil {
		return Jadwal{}, fmt.Errorf("ambil jadwal dashboard: %w", err)
	}

	if len(rows) == 0 {
		return susunJadwal(hariIni, nil, nil), nil
	}

	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}

	siswa, err := r.q.ListSiswaByPertemuan(ctx, ids)
	if err != nil {
		return Jadwal{}, fmt.Errorf("ambil siswa jadwal dashboard: %w", err)
	}
	return susunJadwal(hariIni, rows, siswa), nil
}

func susunJadwal(hariIni time.Time, rows []sqlc.DashboardJadwalRow, siswaRows []sqlc.ListSiswaByPertemuanRow) Jadwal {
	siswa := make(map[uuid.UUID][]SiswaRingkas, len(rows))
	for _, row := range siswaRows {
		siswa[row.PertemuanID] = append(siswa[row.PertemuanID], SiswaRingkas{SiswaID: row.ID, NamaSiswa: row.NamaSiswa})
	}

	jadwal := Jadwal{HariIni: []JadwalItem{}, Mendatang: []JadwalItem{}}
	for _, row := range rows {
		mulai := int(row.JamMulai.Microseconds / 60_000_000)
		item := JadwalItem{
			PertemuanID: row.ID,
			Status:      string(row.Status),
			Tanggal:     row.Tanggal.Time.Format("2006-01-02"),
			JamMulai:    formatJam(mulai),
			JamSelesai:  formatJam(mulai + int(row.DurasiMenit)),
			Siswa:       siswa[row.ID],
		}
		if row.Lokasi != nil {
			item.Lokasi = *row.Lokasi
		}
		if item.Siswa == nil {
			item.Siswa = []SiswaRingkas{}
		}

		if row.Tanggal.Time.After(hariIni) {
			jadwal.Mendatang = append(jadwal.Mendatang, item)
		} else {
			jadwal.HariIni = append(jadwal.HariIni, item)
		}
	}
	return jadwal
}

func (r *Repository) GetTindakLanjut(ctx context.Context, hariIni time.Time) (TindakLanjut, error) {
	row, err := r.q.DashboardTindakLanjut(ctx, tanggalPg(hariIni))
	if err != nil {
		return TindakLanjut{}, fmt.Errorf("ambil tindak lanjut dashboard: %w", err)
	}
	return TindakLanjut(row), nil
}

func (r *Repository) GetTindakLanjutTutor(ctx context.Context, tutorID uuid.UUID, sekarang time.Time) (TindakLanjutTutor, error) {
	row, err := r.q.DashboardTindakLanjutTutor(ctx, sqlc.DashboardTindakLanjutTutorParams{
		TutorID:  tutorID,
		Sekarang: pgtype.Timestamp{Time: sekarang, Valid: true},
	})
	if err != nil {
		return TindakLanjutTutor{}, fmt.Errorf("ambil tindak lanjut dashboard tutor: %w", err)
	}
	return TindakLanjutTutor(row), nil
}

func (r *Repository) GetHonorTutor(ctx context.Context, tutorID uuid.UUID, p Periode) (HonorTutor, error) {
	row, err := r.q.DashboardHonorTutor(ctx, sqlc.DashboardHonorTutorParams{
		TutorID:        tutorID,
		AwalBulan:      tanggalPg(p.AwalBulan),
		AwalBulanDepan: tanggalPg(p.AwalBulanDepan),
	})
	if err != nil {
		return HonorTutor{}, fmt.Errorf("ambil honor dashboard tutor: %w", err)
	}
	return HonorTutor{
		Bulan:             p.AwalBulan.Format(formatBulan),
		HonorDiterima:     row.HonorDiterima,
		HonorBelumDibayar: row.HonorBelumDibayar,
	}, nil
}

func (r *Repository) GetKeuangan(ctx context.Context, p Periode) (Keuangan, error) {
	row, err := r.q.DashboardKeuangan(ctx, sqlc.DashboardKeuanganParams{
		AwalBulan:      tanggalPg(p.AwalBulan),
		AwalBulanDepan: tanggalPg(p.AwalBulanDepan),
	})
	if err != nil {
		return Keuangan{}, fmt.Errorf("ambil keuangan dashboard: %w", err)
	}
	return Keuangan{
		Bulan:           p.AwalBulan.Format(formatBulan),
		UangMasuk:       row.UangMasuk,
		UangKeluar:      row.UangKeluar,
		PendapatanOwner: row.BagiHasilOwner.Add(row.HonorOwner),
		BagiHasilOwner:  row.BagiHasilOwner,
		HonorOwner:      row.HonorOwner,
		SisaTagihan:     row.SisaTagihan,
		SisaHonor:       row.SisaHonor,
	}, nil
}

func (r *Repository) GetGrafik(ctx context.Context, dari, sebelum time.Time) ([]GrafikBulan, error) {
	rows, err := r.q.DashboardGrafik(ctx, sqlc.DashboardGrafikParams{
		Dari:    tanggalPg(dari),
		Sebelum: tanggalPg(sebelum),
	})
	if err != nil {
		return nil, fmt.Errorf("ambil grafik dashboard: %w", err)
	}

	list := make([]GrafikBulan, 0, len(rows))
	for _, row := range rows {
		list = append(list, GrafikBulan{
			Bulan:      row.Bulan.Time.Format(formatBulan),
			UangMasuk:  row.UangMasuk,
			UangKeluar: row.UangKeluar,
		})
	}
	return list, nil
}

func formatJam(menit int) string {
	return fmt.Sprintf("%02d:%02d", menit/60, menit%60)
}

func tanggalPg(t time.Time) pgtype.Date {
	return pgtype.Date{Time: t, Valid: true}
}
