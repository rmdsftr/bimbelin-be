package password

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"bimbelin/internal/platform/httpx"
)

const (
	cost      = 12
	minLength = 8
	maxBytes  = 72
)

func Validate(label, password string) error {
	if strings.TrimSpace(password) == "" {
		return httpx.BadRequest(label+" wajib diisi", nil)
	}
	if utf8.RuneCountInString(password) < minLength {
		return httpx.BadRequest(fmt.Sprintf("%s minimal %d karakter", label, minLength), nil)
	}
	if len(password) > maxBytes {
		return httpx.BadRequest(label+" terlalu panjang", nil)
	}
	return nil
}

func Hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}
