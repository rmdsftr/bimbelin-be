package topik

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
		{test: "berhasil", input: "Pecahan campuran", want: "Pecahan campuran"},
		{test: "spasi di ujung dibuang", input: "  Pecahan ", want: "Pecahan"},
		{test: "spasi ganda dirapikan", input: "Pecahan   campuran", want: "Pecahan campuran"},
		{test: "baris baru dan tab jadi satu spasi", input: "Pecahan\n\tcampuran", want: "Pecahan campuran"},
		{test: "berhasil kalau pas 150 karakter", input: strings.Repeat("é", 150), want: strings.Repeat("é", 150)},
		{test: "ditolak kalau kosong", input: "", wantReason: "Topik tidak boleh kosong"},
		{test: "ditolak kalau hanya spasi", input: "   ", wantReason: "Topik tidak boleh kosong"},
		{test: "ditolak kalau 151 karakter", input: strings.Repeat("a", 151), wantReason: "Topik maksimal 150 karakter"},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			got, err := Validate(c.input)

			if got != c.want {
				t.Errorf("topik = %q, seharusnya %q", got, c.want)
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
