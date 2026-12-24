package users

import (
	"errors"

	"github.com/google/uuid"

	"bimbelin/internal/platform/pagination"
)

var (
	ErrUserNotFound        = errors.New("user tidak ditemukan")
	ErrEmailSudahTerdaftar = errors.New("email sudah terdaftar")
)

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

type RingkasanUsers struct {
	TotalAkun      int64 `json:"total_akun"`
	TotalTutor     int64 `json:"total_tutor"`
	TotalAkunAktif int64 `json:"total_akun_aktif"`
}
