package users

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"bimbelin/internal/platform/database/sqlc"
)

type Repository struct {
	db *pgxpool.Pool
	q  *sqlc.Queries
}

func NewRepository(db *pgxpool.Pool, q *sqlc.Queries) *Repository {
	return &Repository{
		db: db,
		q:  q,
	}
}

func (r *Repository) GetSession(ctx context.Context, id uuid.UUID) (Session, error) {
	row, err := r.q.GetUserPayload(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrUserNotFound
	}
	if err != nil {
		return Session{}, fmt.Errorf("ambil sesi user: %w", err)
	}

	s := Session{
		Role:     string(row.Role),
		IsActive: row.IsActive,
	}
	if row.WebSessionID != nil {
		s.WebSessionID = *row.WebSessionID
	}
	return s, nil
}

func (r *Repository) GetProfile(ctx context.Context, id uuid.UUID) (Profile, error) {
	row, err := r.q.GetUserProfile(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Profile{}, ErrUserNotFound
	}
	if err != nil {
		return Profile{}, fmt.Errorf("ambil profil user: %w", err)
	}

	return Profile{
		ID:    row.ID,
		Nama:  row.Nama,
		Email: row.Email,
		Role:  string(row.Role),
		Foto:  row.Foto,
	}, nil
}
