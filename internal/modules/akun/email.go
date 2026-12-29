package akun

import (
	"time"

	"bimbelin/internal/platform/middleware/auth"
	"bimbelin/internal/sources/mailer"
)

func emailPasswordDiubah(akun Identity, waktu time.Time) mailer.Surat {
	peringatan := "Kalau bukan kamu yang mengubah, masuk lewat Google lalu ganti passwordnya."
	if akun.Role == auth.RoleOwner {
		peringatan = "Kalau bukan kamu yang mengubah, masuk lewat Google lalu ganti passwordnya."
	}
	return mailer.Surat{
		Kepada:     akun.Email,
		Judul:      "Perubahan password akun",
		Cuplikan:   "Password akun Bimbel.in kamu baru aja diubah",
		Nickname:   akun.Nickname,
		Isi:        "Password akun Bimbel.in kamu baru aja diubah.",
		Rincian:    []mailer.Baris{{Label: "Waktu", Nilai: mailer.Waktu(waktu)}},
		Tombol:     "Masuk ke Bimbel.in",
		Tujuan:     "/login",
		Peringatan: peringatan,
	}
}
