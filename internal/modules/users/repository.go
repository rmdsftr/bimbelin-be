package users

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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

func (r *Repository) GetDetailUser(ctx context.Context, id uuid.UUID) (DetailUser, error) {
	row, err := r.q.GetDetailUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailUser{}, ErrUserNotFound
	}
	if err != nil {
		return DetailUser{}, fmt.Errorf("ambil detail akun: %w", err)
	}

	return toDetailUserDomain(row), nil
}

func (r *Repository) UbahRoleUser(ctx context.Context, id uuid.UUID, role string) (DetailUser, error) {
	if err := r.q.UbahRoleUser(ctx, sqlc.UbahRoleUserParams{Role: sqlc.RoleEnum(role), ID: id}); err != nil {
		return DetailUser{}, fmt.Errorf("ubah role akun: %w", err)
	}

	row, err := r.q.GetDetailUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailUser{}, ErrUserNotFound
	}
	if err != nil {
		return DetailUser{}, fmt.Errorf("ambil detail akun: %w", err)
	}
	return toDetailUserDomain(row), nil
}

func (r *Repository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	rows, err := r.q.DeleteUser(ctx, id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return ErrAkunDipakai
	}
	if err != nil {
		return fmt.Errorf("hapus akun: %w", err)
	}
	if rows == 0 {
		return ErrUserNotFound
	}
	return nil
}

func toDetailUserDomain(row sqlc.GetDetailUserRow) DetailUser {
	d := DetailUser{
		ID:              row.ID,
		Nama:            row.Nama,
		Email:           row.Email,
		Role:            string(row.Role),
		Foto:            row.Foto,
		NoHp:            row.NoHp,
		NamaBank:        row.NamaBank,
		NoRekening:      row.NoRekening,
		IsActive:        row.IsActive,
		PunyaPassword:   row.PunyaPassword,
		GoogleTerhubung: row.GoogleTerhubung,
		CreatedAt:       row.CreatedAt.Time,
		UpdatedAt:       row.UpdatedAt.Time,
	}
	if row.LastLoginAt.Valid {
		t := row.LastLoginAt.Time
		d.LastLoginAt = &t
	}
	return d
}

func (r *Repository) UbahStatusUser(ctx context.Context, id uuid.UUID, aktif bool) (DetailUser, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return DetailUser{}, fmt.Errorf("mulai transaksi ubah status akun: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	aktifSekarang, err := q.LockStatusUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailUser{}, ErrUserNotFound
	}
	if err != nil {
		return DetailUser{}, fmt.Errorf("kunci akun: %w", err)
	}

	if aktifSekarang != aktif {
		if !aktif {
			p, err := q.PertemuanTerjadwalTutor(ctx, id)
			if err == nil {
				return DetailUser{}, &AkunMasihTerjadwal{
					NamaMapel: p.NamaMapel,
					Tanggal:   p.Tanggal.Time.Format("2006-01-02"),
				}
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return DetailUser{}, fmt.Errorf("cek pertemuan terjadwal tutor: %w", err)
			}
		}

		if err := q.UbahStatusUser(ctx, sqlc.UbahStatusUserParams{IsActive: aktif, ID: id}); err != nil {
			return DetailUser{}, fmt.Errorf("ubah status akun: %w", err)
		}
	}

	row, err := q.GetDetailUser(ctx, id)
	if err != nil {
		return DetailUser{}, fmt.Errorf("ambil detail akun: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailUser{}, fmt.Errorf("commit ubah status akun: %w", err)
	}
	return toDetailUserDomain(row), nil
}

func (r *Repository) GetListUsers(ctx context.Context, f UserFilter) ([]User, error) {
	users, err := r.q.ListUsers(ctx, sqlc.ListUsersParams{
		Q:        f.Search,
		Role:     roleEnum(f.Role),
		IsActive: f.IsActive,
		Off:      f.Paging.Offset(),
		Lim:      f.Paging.Limit(),
	})
	if err != nil {
		return nil, fmt.Errorf("ambil list akun: %w", err)
	}

	data := make([]User, 0, len(users))
	for _, u := range users {
		data = append(data, User{
			ID:       u.ID,
			Nama:     u.Nama,
			Email:    u.Email,
			Role:     string(u.Role),
			Foto:     u.Foto,
			IsActive: u.IsActive,
		})
	}

	return data, nil
}

func (r *Repository) CountTotalUsers(ctx context.Context, f UserFilter) (int64, error) {
	data, err := r.q.CountUsers(ctx, sqlc.CountUsersParams{
		Q:        f.Search,
		Role:     roleEnum(f.Role),
		IsActive: f.IsActive,
	})
	if err != nil {
		return 0, fmt.Errorf("ambil total akun: %w", err)
	}
	return data, nil
}

func roleEnum(role *string) *sqlc.RoleEnum {
	if role == nil {
		return nil
	}
	r := sqlc.RoleEnum(*role)
	return &r
}

func (r *Repository) CreateUser(ctx context.Context, u NewUser) (User, error) {
	row, err := r.q.CreateUser(ctx, sqlc.CreateUserParams{
		ID:         uuid.New(),
		Nama:       u.Nama,
		Email:      u.Email,
		Role:       sqlc.RoleEnum(u.Role),
		NoHp:       u.NoHp,
		NamaBank:   u.NamaBank,
		NoRekening: u.NoRekening,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_lower_key" {
		return User{}, ErrEmailSudahTerdaftar
	}
	if err != nil {
		return User{}, fmt.Errorf("simpan akun baru: %w", err)
	}

	return User{
		ID:       row.ID,
		Nama:     row.Nama,
		Email:    row.Email,
		Role:     string(row.Role),
		Foto:     row.Foto,
		IsActive: row.IsActive,
	}, nil
}

func (r *Repository) GetRingkasan(ctx context.Context) (RingkasanUsers, error) {
	row, err := r.q.RingkasanUsers(ctx)
	if err != nil {
		return RingkasanUsers{}, fmt.Errorf("ambil ringkasan akun: %w", err)
	}
	return RingkasanUsers{
		TotalAkun:      row.TotalAkun,
		TotalTutor:     row.TotalTutor,
		TotalAkunAktif: row.TotalAkunAktif,
	}, nil
}
