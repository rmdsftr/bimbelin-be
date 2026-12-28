package users

import (
	"io"
	"mime/multipart"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/helpers/pagination"
)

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
