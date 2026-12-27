package nickname

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"bimbelin/internal/platform/httpx"
)

func TestValidate(t *testing.T) {
	cases := []struct {
		test       string
		input      string
		want       string
		wantReason string
	}{
		{test: "berhasil", input: "Acil", want: "Acil"},
		{test: "spasi di ujung dibuang", input: "  Acil ", want: "Acil"},
		{test: "berhasil kalau pas 100 karakter", input: strings.Repeat("é", 100), want: strings.Repeat("é", 100)},
		{test: "ditolak kalau kosong", input: "", wantReason: "Nickname wajib diisi"},
		{test: "ditolak kalau hanya spasi", input: "   ", wantReason: "Nickname wajib diisi"},
		{test: "ditolak kalau 101 karakter", input: strings.Repeat("a", 101), wantReason: "Nickname maksimal 100 karakter"},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			got, err := Validate(c.input)

			if got != c.want {
				t.Errorf("nickname = %q, seharusnya %q", got, c.want)
			}
			if c.wantReason == "" {
				if err != nil {
					t.Errorf("error = %v, seharusnya kosong", err)
				}
				return
			}
			var appErr *httpx.AppError
			if !errors.As(err, &appErr) || appErr.Code() != http.StatusBadRequest || appErr.Reason != c.wantReason {
				t.Errorf("error = %v, seharusnya 400 %q", err, c.wantReason)
			}
		})
	}
}
