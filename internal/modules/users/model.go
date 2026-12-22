package users

import (
	"errors"

	"github.com/google/uuid"
)

var ErrUserNotFound = errors.New("user tidak ditemukan")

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
