package users

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"bimbelin/internal/platform/middleware/auth"
)

type repository interface {
	GetSession(ctx context.Context, id uuid.UUID) (Session, error)
	GetProfile(ctx context.Context, id uuid.UUID) (Profile, error)
}

type Service struct {
	repo repository
}

func NewService(r repository) *Service {
	return &Service{
		repo: r,
	}
}

func (s *Service) GetSession(ctx context.Context, id uuid.UUID) (auth.User, error) {
	sess, err := s.repo.GetSession(ctx, id)
	if errors.Is(err, ErrUserNotFound) {
		return auth.User{}, auth.ErrUserNotFound
	}
	if err != nil {
		return auth.User{}, err
	}

	return auth.User{
		WebSessionID: sess.WebSessionID,
		Role:         sess.Role,
		IsActive:     sess.IsActive,
	}, nil
}

func (s *Service) GetProfile(ctx context.Context, id uuid.UUID) (Profile, error) {
	return s.repo.GetProfile(ctx, id)
}
