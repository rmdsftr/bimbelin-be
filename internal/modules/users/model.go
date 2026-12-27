package users

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/helpers/optional"
	"bimbelin/internal/helpers/pagination"
)

var (
	ErrUserNotFound        = errors.New("user tidak ditemukan")
	ErrEmailSudahTerdaftar = errors.New("email sudah terdaftar")
	ErrAkunDipakai         = errors.New("akun sudah punya riwayat")
	ErrFotoBelumAda        = errors.New("foto profil belum ada")
	ErrOwnerSudahAda       = errors.New("akun owner sudah ada, tidak ada yang diubah")
)

type PenyimpananFoto interface {
	Upload(ctx context.Context, key string, body io.Reader, size int64, contentType string) error
	Hapus(ctx context.Context, key string) error
	URLSementara(ctx context.Context, key string, ttl time.Duration) (string, error)
}

type AkunMasihTerjadwal struct {
	NamaMapel string
	Tanggal   string
}

func (e *AkunMasihTerjadwal) Error() string {
	return fmt.Sprintf("akun masih terdaftar sebagai tutor di pertemuan %s tanggal %s yang masih terjadwal", e.NamaMapel, e.Tanggal)
}

type Session struct {
	WebSessionID string
	Role         string
	IsActive     bool
}

type Profile struct {
	ID            uuid.UUID
	Nama          string
	Nickname      string
	Email         string
	Role          string
	Foto          *string
	NoHp          *string
	NamaBank      *string
	NoRekening    *string
	PunyaPassword bool
	LastLoginAt   *time.Time
	CreatedAt     time.Time
}

type User struct {
	ID       uuid.UUID
	Nama     string
	Email    string
	Role     string
	Foto     *string
	IsActive bool
}

type DetailUser struct {
	ID              uuid.UUID
	Nama            string
	Nickname        string
	Email           string
	Role            string
	Foto            *string
	NoHp            *string
	NamaBank        *string
	NoRekening      *string
	IsActive        bool
	PunyaPassword   bool
	GoogleTerhubung bool
	LastLoginAt     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type ListParams struct {
	Search string
	Role   string
	Status string
	Paging pagination.Params
}

type UserFilter struct {
	Search   *string
	Role     *string
	IsActive *bool
	Paging   pagination.Params
}

type CreateUserRequest struct {
	Nama       string `json:"nama"`
	Nickname   string `json:"nickname"`
	Email      string `json:"email"`
	Role       string `json:"role"`
	NoHp       string `json:"no_hp"`
	NamaBank   string `json:"nama_bank"`
	NoRekening string `json:"no_rekening"`
}

type NewUser struct {
	Nama       string
	Nickname   string
	Email      string
	Role       string
	NoHp       *string
	NamaBank   *string
	NoRekening *string
}

type NewOwner struct {
	Nama     string
	Email    string
	Password string
}

type userListItemResponse struct {
	UserID string  `json:"user_id"`
	Nama   string  `json:"nama"`
	Email  string  `json:"email"`
	Role   string  `json:"role"`
	Foto   *string `json:"foto"`
	Status string  `json:"status"`
}

type UbahStatusUserRequest struct {
	Status string `json:"status"`
}

type UbahRoleUserRequest struct {
	Role string `json:"role"`
}

type UbahDataUserRequest struct {
	Nama       optional.Value[string] `json:"nama"`
	Nickname   optional.Value[string] `json:"nickname"`
	NoHp       optional.Value[string] `json:"no_hp"`
	NamaBank   optional.Value[string] `json:"nama_bank"`
	NoRekening optional.Value[string] `json:"no_rekening"`
}

type UbahDataUser struct {
	ID            uuid.UUID
	SetNama       bool
	Nama          string
	SetNickname   bool
	Nickname      string
	SetNoHp       bool
	NoHp          *string
	SetNamaBank   bool
	NamaBank      *string
	SetNoRekening bool
	NoRekening    *string
}

type UbahFotoUserInput struct {
	Foto []*multipart.FileHeader
}

type FotoBaru struct {
	Key         string
	Isi         io.Reader
	Ukuran      int64
	ContentType string
}

type detailUserResponse struct {
	UserID          string     `json:"user_id"`
	Nama            string     `json:"nama"`
	Nickname        string     `json:"nickname"`
	Email           string     `json:"email"`
	Role            string     `json:"role"`
	Foto            *string    `json:"foto"`
	NoHp            *string    `json:"no_hp"`
	NamaBank        *string    `json:"nama_bank"`
	NoRekening      *string    `json:"no_rekening"`
	Status          string     `json:"status"`
	PunyaPassword   bool       `json:"punya_password"`
	GoogleTerhubung bool       `json:"google_terhubung"`
	LastLoginAt     *time.Time `json:"last_login_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type RingkasanUsers struct {
	TotalAkun      int64 `json:"total_akun"`
	TotalTutor     int64 `json:"total_tutor"`
	TotalAkunAktif int64 `json:"total_akun_aktif"`
}
