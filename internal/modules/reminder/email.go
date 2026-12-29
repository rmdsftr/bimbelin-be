package reminder

import (
	"fmt"
	"time"

	"bimbelin/internal/sources/mailer"
)

func suratReminder(t Tutor, tanggal time.Time) mailer.Surat {
	rincian := make([]mailer.Baris, 0, len(t.Kelas))
	for _, k := range t.Kelas {
		rincian = append(rincian, barisKelas(k))
	}
	return mailer.Surat{
		Kepada:   t.Email,
		Judul:    "Reminder jadwal mengajar",
		Cuplikan: fmt.Sprintf("Besok %d kelas, mulai %s", len(t.Kelas), jam(t.Kelas[0].MulaiMenit)),
		Nickname: t.Nickname,
		Isi:      fmt.Sprintf("Besok %s, kamu mengajar %d kelas.", mailer.TanggalPenuh(tanggal), len(t.Kelas)),
		Rincian:  rincian,
		Tombol:   "Lihat jadwal",
		Tujuan:   fmt.Sprintf("/%s/pertemuan", t.Role),
		Kunci:    fmt.Sprintf("reminder/%s/%s", tanggal.Format(time.DateOnly), t.ID),
	}
}

func barisKelas(k Kelas) mailer.Baris {
	tambahan := fmt.Sprintf("%d siswa", k.JumlahSiswa)
	if k.Lokasi != "" {
		tambahan = k.Lokasi + "\n" + tambahan
	}
	return mailer.Baris{
		Label:    jam(k.MulaiMenit) + " – " + jam(k.MulaiMenit+k.DurasiMenit),
		Nilai:    k.NamaMapel,
		Tambahan: tambahan,
	}
}

func jam(menit int) string {
	return fmt.Sprintf("%02d.%02d", menit/60, menit%60)
}
