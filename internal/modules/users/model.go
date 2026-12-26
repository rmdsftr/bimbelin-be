package users

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/platform/pagination"
)

var (
	ErrUserNotFound        = errors.New("user tidak ditemukan")
	ErrEmailSudahTerdaftar = errors.New("email sudah terdaftar")
	ErrAkunDipakai         = errors.New("akun sudah punya riwayat")
)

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
	ID    uuid.UUID
	Nama  string
	Email string
	Role  string
	Foto  *string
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
	Email      string `json:"email"`
	Role       string `json:"role"`
	NoHp       string `json:"no_hp"`
	NamaBank   string `json:"nama_bank"`
	NoRekening string `json:"no_rekening"`
}

type NewUser struct {
	Nama       string
	Email      string
	Role       string
	NoHp       *string
	NamaBank   *string
	NoRekening *string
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

type detailUserResponse struct {
	UserID          string     `json:"user_id"`
	Nama            string     `json:"nama"`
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
