package health

import (
	"context"
	"time"

	"bimbelin/internal/platform/httpx"
)

const batasCek = 2 * time.Second

type repository interface {
	Ping(ctx context.Context) error
}

type Service struct {
	repo repository
}

func NewService(repo repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Cek(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, batasCek)
	defer cancel()

	if err := s.repo.Ping(ctx); err != nil {
		return httpx.ServiceUnavailable("Layanan sedang bermasalah", err)
	}
	return nil
}
