package dashboard

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	jumlahBulanGrafik   = 6
	maksJadwalMendatang = 5
	formatBulan         = "2006-01"
)

var zonaWIB = time.FixedZone("WIB", 7*60*60)

type repository interface {
	GetRingkasan(ctx context.Context, p Periode, tutorID *uuid.UUID) (Ringkasan, error)
	GetJadwal(ctx context.Context, hariIni time.Time, maksMendatang int32, tutorID *uuid.UUID) (Jadwal, error)
	GetTindakLanjut(ctx context.Context, hariIni time.Time) (TindakLanjut, error)
	GetKeuangan(ctx context.Context, p Periode) (Keuangan, error)
	GetGrafik(ctx context.Context, dari, sebelum time.Time) ([]GrafikBulan, error)
	GetTindakLanjutTutor(ctx context.Context, tutorID uuid.UUID, sekarang time.Time) (TindakLanjutTutor, error)
	GetHonorTutor(ctx context.Context, tutorID uuid.UUID, p Periode) (HonorTutor, error)
}

type Service struct {
	repo repository
}

func NewService(repo repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) GetRingkasan(ctx context.Context) (Ringkasan, error) {
	return s.repo.GetRingkasan(ctx, periodeWIB(time.Now()), nil)
}

func (s *Service) GetJadwal(ctx context.Context) (Jadwal, error) {
	return s.repo.GetJadwal(ctx, periodeWIB(time.Now()).HariIni, maksJadwalMendatang, nil)
}

func (s *Service) GetTindakLanjut(ctx context.Context) (TindakLanjut, error) {
	return s.repo.GetTindakLanjut(ctx, periodeWIB(time.Now()).HariIni)
}

func (s *Service) GetKeuangan(ctx context.Context) (Keuangan, error) {
	return s.repo.GetKeuangan(ctx, periodeWIB(time.Now()))
}

func (s *Service) GetGrafik(ctx context.Context) ([]GrafikBulan, error) {
	p := periodeWIB(time.Now())
	dari := p.AwalBulan.AddDate(0, 1-jumlahBulanGrafik, 0)

	isi, err := s.repo.GetGrafik(ctx, dari, p.AwalBulanDepan)
	if err != nil {
		return nil, err
	}
	return lengkapiBulan(dari, isi), nil
}

func (s *Service) GetRingkasanTutor(ctx context.Context, tutorID uuid.UUID) (Ringkasan, error) {
	return s.repo.GetRingkasan(ctx, periodeWIB(time.Now()), &tutorID)
}

func (s *Service) GetJadwalTutor(ctx context.Context, tutorID uuid.UUID) (Jadwal, error) {
	return s.repo.GetJadwal(ctx, periodeWIB(time.Now()).HariIni, maksJadwalMendatang, &tutorID)
}

func (s *Service) GetTindakLanjutTutor(ctx context.Context, tutorID uuid.UUID) (TindakLanjutTutor, error) {
	return s.repo.GetTindakLanjutTutor(ctx, tutorID, periodeWIB(time.Now()).Sekarang)
}

func (s *Service) GetHonorTutor(ctx context.Context, tutorID uuid.UUID) (HonorTutor, error) {
	return s.repo.GetHonorTutor(ctx, tutorID, periodeWIB(time.Now()))
}

func lengkapiBulan(dari time.Time, isi []GrafikBulan) []GrafikBulan {
	perBulan := make(map[string]GrafikBulan, len(isi))
	for _, g := range isi {
		perBulan[g.Bulan] = g
	}

	list := make([]GrafikBulan, jumlahBulanGrafik)
	for i := range list {
		bulan := dari.AddDate(0, i, 0).Format(formatBulan)
		list[i] = perBulan[bulan]
		list[i].Bulan = bulan
	}
	return list
}

func periodeWIB(now time.Time) Periode {
	n := now.In(zonaWIB)
	awalBulan := time.Date(n.Year(), n.Month(), 1, 0, 0, 0, 0, time.UTC)
	return Periode{
		Sekarang:       time.Date(n.Year(), n.Month(), n.Day(), n.Hour(), n.Minute(), n.Second(), 0, time.UTC),
		HariIni:        time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC),
		AwalBulan:      awalBulan,
		AwalBulanDepan: awalBulan.AddDate(0, 1, 0),
	}
}
