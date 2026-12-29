package reminder

import (
	"context"
	"log/slog"
	"time"

	"bimbelin/internal/sources/mailer"
)

type repository interface {
	ListTutorMengajar(ctx context.Context, tanggal time.Time) ([]Tutor, error)
}

type pengirimEmail interface {
	Kirim(s mailer.Surat)
}

type Service struct {
	repo  repository
	email pengirimEmail
}

func NewService(repo repository, email pengirimEmail) *Service {
	return &Service{
		repo:  repo,
		email: email,
	}
}

func (s *Service) KirimReminder(ctx context.Context, tanggal time.Time) error {
	tutor, err := s.repo.ListTutorMengajar(ctx, tanggal)
	if err != nil {
		return err
	}
	for _, t := range tutor {
		s.email.Kirim(suratReminder(t, tanggal))
	}
	slog.Info("reminder jadwal mengajar disiapkan", slog.String("tanggal", tanggal.Format(time.DateOnly)), slog.Int("tutor", len(tutor)))
	return nil
}
