package akun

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

func (r *Repository) GetUserbyEmail(ctx context.Context, email string) (Identity, error) {
	user, err := r.q.GetUserIdentityByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return Identity{}, ErrAkunNotFound
	}
	if err != nil {
		return Identity{}, fmt.Errorf("ambil akun berdasarkan email: %w", err)
	}

	return Identity{
		ID:           user.ID,
		Nama:         user.Nama,
		Nickname:     user.Nickname,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		GoogleID:     user.GoogleID,
		Role:         string(user.Role),
		IsActive:     user.IsActive,
	}, nil
}

func (r *Repository) GetUserbyGoogleID(ctx context.Context, googleID string) (Identity, error) {
	user, err := r.q.GetUserIdentityByGoogleID(ctx, &googleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Identity{}, ErrAkunNotFound
	}
	if err != nil {
		return Identity{}, fmt.Errorf("ambil akun berdasarkan google id: %w", err)
	}

	return Identity{
		ID:           user.ID,
		Nama:         user.Nama,
		Nickname:     user.Nickname,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		GoogleID:     user.GoogleID,
		Role:         string(user.Role),
		IsActive:     user.IsActive,
	}, nil
}

func (r *Repository) GetUserbyID(ctx context.Context, id uuid.UUID) (Identity, error) {
	user, err := r.q.GetUserIdentityByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Identity{}, ErrAkunNotFound
	}
	if err != nil {
		return Identity{}, fmt.Errorf("ambil akun berdasarkan id: %w", err)
	}

	return Identity{
		ID:           user.ID,
		Nama:         user.Nama,
		Nickname:     user.Nickname,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		GoogleID:     user.GoogleID,
		Role:         string(user.Role),
		IsActive:     user.IsActive,
	}, nil
}

func (r *Repository) GantiPassword(ctx context.Context, g GantiPassword) error {
	n, err := r.q.GantiPassword(ctx, sqlc.GantiPasswordParams{
		PasswordBaru: g.HashBaru,
		ID:           g.ID,
		Sesi:         g.Sesi,
		PasswordLama: g.HashLama,
	})
	if err != nil {
		return fmt.Errorf("ganti password: %w", err)
	}
	if n == 0 {
		return ErrPasswordBerubah
	}
	return nil
}

func (r *Repository) LinkGoogleID(ctx context.Context, id uuid.UUID, googleID string) error {
	n, err := r.q.LinkGoogleID(ctx, sqlc.LinkGoogleIDParams{
		ID:       id,
		GoogleID: &googleID,
	})
	if err != nil {
		return fmt.Errorf("tautkan akun google: %w", err)
	}
	if n == 0 {
		return ErrGoogleSudahTertaut
	}
	return nil
}

func (r *Repository) SetWebSession(ctx context.Context, id uuid.UUID, sessionID string) error {
	err := r.q.SetWebSession(ctx, sqlc.SetWebSessionParams{
		ID:           id,
		WebSessionID: &sessionID,
	})
	if err != nil {
		return fmt.Errorf("simpan sesi login: %w", err)
	}
	return nil
}

func (r *Repository) ClearWebSession(ctx context.Context, id uuid.UUID, sessionID string) error {
	err := r.q.ClearWebSession(ctx, sqlc.ClearWebSessionParams{
		ID:           id,
		WebSessionID: &sessionID,
	})
	if err != nil {
		return fmt.Errorf("hapus sesi login: %w", err)
	}
	return nil
}
