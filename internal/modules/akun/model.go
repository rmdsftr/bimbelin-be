package akun

import (
	"errors"

	"github.com/google/uuid"

	"bimbelin/internal/platform/middleware/auth"
)

var (
	ErrAkunNotFound       = errors.New("akun tidak ditemukan")
	ErrGoogleSudahTertaut = errors.New("akun sudah terhubung dengan akun google lain")
	ErrPasswordBerubah    = errors.New("password atau sesi sudah berubah")
)

type LoginEmail struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginGoogle struct {
	IDToken string `json:"id_token"`
}

type GantiPasswordRequest struct {
	PasswordLama string `json:"password_lama"`
	IDToken      string `json:"id_token"`
	PasswordBaru string `json:"password_baru"`
}

type GantiPassword struct {
	ID       uuid.UUID
	HashLama *string
	HashBaru string
	Sesi     string
}

type Identity struct {
	ID           uuid.UUID
	Nama         string
	PasswordHash *string
	GoogleID     *string
	Role         string
	IsActive     bool
}

type LoginResult struct {
	Tokens auth.TokenPair
	UserID string
	Nama   string
	Role   string
}

type loginResponse struct {
	UserID string `json:"user_id"`
	Nama   string `json:"nama"`
	Role   string `json:"role"`
}