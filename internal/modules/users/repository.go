package users

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"bimbelin/internal/platform/database/sqlc"
)

const (
	ttlURLFoto     = time.Hour
	batasHapusFoto = 5 * time.Second
)

type Repository struct {
	db   *pgxpool.Pool
	q    *sqlc.Queries
	foto PenyimpananFoto
}

func NewRepository(db *pgxpool.Pool, q *sqlc.Queries, foto PenyimpananFoto) *Repository {
	return &Repository{
		db:   db,
		q:    q,
		foto: foto,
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

	foto, err := r.urlFoto(ctx, row.Foto)
	if err != nil {
		return Profile{}, err
	}

	return Profile{
		ID:            row.ID,
		Nama:          row.Nama,
		Nickname:      row.Nickname,
		Email:         row.Email,
		Role:          string(row.Role),
		Foto:          foto,
		NoHp:          row.NoHp,
		NamaBank:      row.NamaBank,
		NoRekening:    row.NoRekening,
		PunyaPassword: row.PunyaPassword,
		LastLoginAt:   waktuOpsional(row.LastLoginAt),
		CreatedAt:     row.CreatedAt.Time,
	}, nil
}

func (r *Repository) GetDetailUser(ctx context.Context, id uuid.UUID) (DetailUser, error) {
	return r.bacaDetailUser(ctx, r.q, id)
}

func (r *Repository) bacaDetailUser(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (DetailUser, error) {
	row, err := q.GetDetailUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailUser{}, ErrUserNotFound
	}
	if err != nil {
		return DetailUser{}, fmt.Errorf("ambil detail akun: %w", err)
	}

	d := toDetailUserDomain(row)
	if d.Foto, err = r.urlFoto(ctx, row.Foto); err != nil {
		return DetailUser{}, err
	}
	return d, nil
}

func (r *Repository) urlFoto(ctx context.Context, key *string) (*string, error) {
	if key == nil {
		return nil, nil
	}
	url, err := r.foto.URLSementara(ctx, *key, ttlURLFoto)
	if err != nil {
		return nil, fmt.Errorf("buat url foto profil: %w", err)
	}
	return &url, nil
}

func (r *Repository) hapusFoto(ctx context.Context, key string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), batasHapusFoto)
	defer cancel()

	if err := r.foto.Hapus(ctx, key); err != nil {
		slog.ErrorContext(ctx, "hapus foto profil gagal", slog.String("key", key), slog.Any("error", err))
	}
}

func (r *Repository) UbahDataUser(ctx context.Context, u UbahDataUser) (DetailUser, error) {
	rows, err := r.q.UbahDataUser(ctx, sqlc.UbahDataUserParams{
		SetNama:       u.SetNama,
		Nama:          u.Nama,
		SetNickname:   u.SetNickname,
		Nickname:      u.Nickname,
		SetNoHp:       u.SetNoHp,
		NoHp:          u.NoHp,
		SetNamaBank:   u.SetNamaBank,
		NamaBank:      u.NamaBank,
		SetNoRekening: u.SetNoRekening,
		NoRekening:    u.NoRekening,
		ID:            u.ID,
	})
	if err != nil {
		return DetailUser{}, fmt.Errorf("ubah data akun: %w", err)
	}
	if rows == 0 {
		return DetailUser{}, ErrUserNotFound
	}
	return r.bacaDetailUser(ctx, r.q, u.ID)
}

func (r *Repository) UbahFotoUser(ctx context.Context, id uuid.UUID, foto FotoBaru) (DetailUser, error) {
	if err := r.foto.Upload(ctx, foto.Key, foto.Isi, foto.Ukuran, foto.ContentType); err != nil {
		r.hapusFoto(ctx, foto.Key)
		return DetailUser{}, fmt.Errorf("upload foto profil: %w", err)
	}

	d, lama, err := r.simpanFotoUser(ctx, id, &foto.Key)
	if err != nil {
		r.hapusFoto(ctx, foto.Key)
		return DetailUser{}, err
	}

	if lama != nil {
		r.hapusFoto(ctx, *lama)
	}
	return d, nil
}

func (r *Repository) HapusFotoUser(ctx context.Context, id uuid.UUID) (DetailUser, error) {
	d, lama, err := r.simpanFotoUser(ctx, id, nil)
	if err != nil {
		return DetailUser{}, err
	}

	r.hapusFoto(ctx, *lama)
	return d, nil
}

func (r *Repository) simpanFotoUser(ctx context.Context, id uuid.UUID, key *string) (DetailUser, *string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return DetailUser{}, nil, fmt.Errorf("mulai transaksi ubah foto profil: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	lama, err := q.LockFotoUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailUser{}, nil, ErrUserNotFound
	}
	if err != nil {
		return DetailUser{}, nil, fmt.Errorf("kunci foto profil: %w", err)
	}
	if key == nil && lama == nil {
		return DetailUser{}, nil, ErrFotoBelumAda
	}

	if err := q.UbahFotoUser(ctx, sqlc.UbahFotoUserParams{Foto: key, ID: id}); err != nil {
		return DetailUser{}, nil, fmt.Errorf("simpan foto profil: %w", err)
	}

	d, err := r.bacaDetailUser(ctx, q, id)
	if err != nil {
		return DetailUser{}, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailUser{}, nil, fmt.Errorf("commit ubah foto profil: %w", err)
	}
	return d, lama, nil
}

func (r *Repository) UbahRoleUser(ctx context.Context, id uuid.UUID, role string) (DetailUser, error) {
	if err := r.q.UbahRoleUser(ctx, sqlc.UbahRoleUserParams{Role: sqlc.RoleEnum(role), ID: id}); err != nil {
		return DetailUser{}, fmt.Errorf("ubah role akun: %w", err)
	}
	return r.bacaDetailUser(ctx, r.q, id)
}

func (r *Repository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	foto, err := r.q.DeleteUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrUserNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return ErrAkunDipakai
	}
	if err != nil {
		return fmt.Errorf("hapus akun: %w", err)
	}

	if foto != nil {
		r.hapusFoto(ctx, *foto)
	}
	return nil
}

func toDetailUserDomain(row sqlc.GetDetailUserRow) DetailUser {
	return DetailUser{
		ID:              row.ID,
		Nama:            row.Nama,
		Nickname:        row.Nickname,
		Email:           row.Email,
		Role:            string(row.Role),
		NoHp:            row.NoHp,
		NamaBank:        row.NamaBank,
		NoRekening:      row.NoRekening,
		IsActive:        row.IsActive,
		PunyaPassword:   row.PunyaPassword,
		GoogleTerhubung: row.GoogleTerhubung,
		LastLoginAt:     waktuOpsional(row.LastLoginAt),
		CreatedAt:       row.CreatedAt.Time,
		UpdatedAt:       row.UpdatedAt.Time,
	}
}

func waktuOpsional(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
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

	d, err := r.bacaDetailUser(ctx, q, id)
	if err != nil {
		return DetailUser{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailUser{}, fmt.Errorf("commit ubah status akun: %w", err)
	}
	return d, nil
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
		foto, err := r.urlFoto(ctx, u.Foto)
		if err != nil {
			return nil, err
		}
		data = append(data, User{
			ID:       u.ID,
			Nama:     u.Nama,
			Email:    u.Email,
			Role:     string(u.Role),
			Foto:     foto,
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
		Nickname:   u.Nickname,
		Email:      u.Email,
		Role:       sqlc.RoleEnum(u.Role),
		NoHp:       u.NoHp,
		NamaBank:   u.NamaBank,
		NoRekening: u.NoRekening,
	})
	if emailSudahTerdaftar(err) {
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

func (r *Repository) CreateFirstOwner(ctx context.Context, u NewUser, passwordHash string) error {
	n, err := r.q.CreateFirstOwner(ctx, sqlc.CreateFirstOwnerParams{
		ID:       uuid.New(),
		Nama:     u.Nama,
		Nickname: u.Nickname,
		Email:    u.Email,
		Password: passwordHash,
	})
	if emailSudahTerdaftar(err) {
		return ErrEmailSudahTerdaftar
	}
	if err != nil {
		return fmt.Errorf("simpan akun owner pertama: %w", err)
	}
	if n == 0 {
		return ErrOwnerSudahAda
	}
	return nil
}

func emailSudahTerdaftar(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_lower_key"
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
