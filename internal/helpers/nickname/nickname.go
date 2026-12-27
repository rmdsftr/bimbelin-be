package nickname

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"bimbelin/internal/platform/httpx"
)

const maxLength = 100

func Validate(s string) (string, error) {
	nickname := strings.TrimSpace(s)
	if nickname == "" {
		return "", httpx.BadRequest("Nickname wajib diisi", nil)
	}
	if utf8.RuneCountInString(nickname) > maxLength {
		return "", httpx.BadRequest(fmt.Sprintf("Nickname maksimal %d karakter", maxLength), nil)
	}
	return nickname, nil
}
