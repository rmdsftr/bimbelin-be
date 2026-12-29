package topik

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"bimbelin/internal/platform/httpx"
)

const maxLength = 150

func Validate(s string) (string, error) {
	topik := strings.Join(strings.Fields(s), " ")
	if topik == "" {
		return "", httpx.BadRequest("Topik tidak boleh kosong", nil)
	}
	if utf8.RuneCountInString(topik) > maxLength {
		return "", httpx.BadRequest(fmt.Sprintf("Topik maksimal %d karakter", maxLength), nil)
	}
	return topik, nil
}
