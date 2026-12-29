package users

import (
	"fmt"

	"bimbelin/internal/platform/middleware/auth"
	"bimbelin/internal/sources/mailer"
)

func emailAkunBaru(u NewUser) mailer.Surat {
	didaftarkan := fmt.Sprintf("Kamu baru aja didaftarkan sebagai %s di Bimbel.in", u.Role)
	return mailer.Surat{
		Kepada:   u.Email,
		Judul:    "Pendaftaran Akun",
		Cuplikan: didaftarkan,
		Nickname: u.Nickname,
		Isi:      didaftarkan + ". Masuk menggunakan akun Google yang terdaftar.",
		Rincian:  []mailer.Baris{{Label: "Akun Google", Nilai: u.Email}},
		Tombol:   "Masuk ke Bimbel.in",
		Tujuan:   "/login",
	}
}

func emailRekeningDiubah(lama, baru DetailUser) mailer.Surat {
	rekening := baru
	kalimat := "No. rekening kamu baru aja diubah"
	penghubung := " jadi "
	if baru.NoRekening == nil {
		rekening = lama
		kalimat = "No. rekening kamu baru aja dihapus"
		penghubung = ": "
	}

	nomor := nomorTersamar(isi(rekening.NoRekening))
	cuplikan := nomor
	rincian := []mailer.Baris{{Label: "No. rekening", Nilai: nomor}}
	if bank := isi(rekening.NamaBank); bank != "" {
		cuplikan = bank + " " + nomor
		rincian = []mailer.Baris{{Label: "Bank", Nilai: bank}, {Label: "No. rekening", Nilai: nomor}}
	}

	peringatan := "Kalau bukan kamu yang mengubah, segera kabari owner."
	if baru.Role == auth.RoleOwner {
		peringatan = "Kalau bukan kamu yang mengubah, segera ganti password akunmu."
	}

	return mailer.Surat{
		Kepada:     baru.Email,
		Judul:      "Perubahan No. Rekening",
		Cuplikan:   kalimat + penghubung + cuplikan,
		Nickname:   baru.Nickname,
		Isi:        kalimat + ".",
		Rincian:    rincian,
		Tombol:     "Lihat profil",
		Tujuan:     "/" + baru.Role + "/profil",
		Peringatan: peringatan,
	}
}

func nomorTersamar(nomor string) string {
	return "•••• " + nomor[max(0, len(nomor)-4):]
}
