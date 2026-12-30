package aktivitas

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
)

const batasCatat = 3 * time.Second

var zonaWIB = time.FixedZone("WIB", 7*60*60)

type repository interface {
	CreateLog(ctx context.Context, userID uuid.UUID, aktivitas string) error
	GetListLog(ctx context.Context, f LogFilter) ([]LogAktivitas, int64, error)
}

type Service struct {
	repo repository
}

func NewService(repo repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Catat(ctx context.Context, userID uuid.UUID, aktivitas string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), batasCatat)
	defer cancel()

	if err := s.repo.CreateLog(ctx, userID, aktivitas); err != nil {
		slog.ErrorContext(ctx, "catat aktivitas gagal", slog.Any("user_id", userID), slog.String("aktivitas", aktivitas), slog.Any("error", err))
	}
}

func (s *Service) GetListLog(ctx context.Context, p ListLogParams) ([]LogAktivitas, int64, error) {
	f, err := buildLogFilter(p)
	if err != nil {
		return nil, 0, err
	}
	return s.repo.GetListLog(ctx, f)
}

func buildLogFilter(p ListLogParams) (LogFilter, error) {
	f := LogFilter{Paging: p.Paging}

	if search := strings.TrimSpace(p.Search); search != "" {
		f.Search = &search
	}

	dari, err := tanggalQuery("tanggal_dari", p.TanggalDari)
	if err != nil {
		return LogFilter{}, err
	}
	sampai, err := tanggalQuery("tanggal_sampai", p.TanggalSampai)
	if err != nil {
		return LogFilter{}, err
	}
	if dari != nil && sampai != nil && dari.After(*sampai) {
		return LogFilter{}, httpx.BadRequest("Query tanggal_dari tidak boleh setelah tanggal_sampai", nil)
	}
	f.Dari = dari
	if sampai != nil {
		sebelum := sampai.AddDate(0, 0, 1)
		f.Sebelum = &sebelum
	}

	return f, nil
}

func tanggalQuery(nama, raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	t, err := time.ParseInLocation("2006-01-02", raw, zonaWIB)
	if err != nil {
		return nil, httpx.BadRequest(fmt.Sprintf("Query %s harus berformat YYYY-MM-DD", nama), err)
	}
	return &t, nil
}
