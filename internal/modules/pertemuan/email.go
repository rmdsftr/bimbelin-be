package pertemuan

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/sources/mailer"
)

const maksNamaSiswa = 3

type pengirimEmail interface {
	Kirim(s mailer.Surat)
}

func (s *Service) emailJadwalBaru(p PertemuanEmail, tutorIDs []uuid.UUID, pelaku uuid.UUID) {
	if sudahBerakhir(p.JadwalPertemuan, time.Now()) {
		return
	}
	for _, t := range p.Tutor {
		if t.ID == pelaku || !slices.Contains(tutorIDs, t.ID) {
			continue
		}
		s.email.Kirim(suratJadwalBaru(p, t))
	}
}

func (s *Service) emailJadwalDiubah(lama, baru PertemuanEmail, pelaku uuid.UUID) {
	if jadwalSama(lama.JadwalPertemuan, baru.JadwalPertemuan) && lama.Lokasi == baru.Lokasi {
		return
	}
	sekarang := time.Now()
	if sudahBerakhir(lama.JadwalPertemuan, sekarang) && sudahBerakhir(baru.JadwalPertemuan, sekarang) {
		return
	}
	for _, t := range baru.Tutor {
		if t.ID != pelaku {
			s.email.Kirim(suratJadwalDiubah(lama, baru, t))
		}
	}
}

func (s *Service) emailDibatalkan(p PertemuanEmail, pelaku uuid.UUID) {
	if sudahBerakhir(p.JadwalPertemuan, time.Now()) {
		return
	}
	for _, t := range p.Tutor {
		if t.ID != pelaku {
			s.email.Kirim(suratDibatalkan(p, t))
		}
	}
}

func (s *Service) emailDihapus(p PertemuanEmail, pelaku uuid.UUID) {
	if sudahBerakhir(p.JadwalPertemuan, time.Now()) {
		return
	}
	for _, t := range p.Tutor {
		if t.ID != pelaku {
			s.email.Kirim(suratDihapus(p, t))
		}
	}
}

func (s *Service) emailTutorDikeluarkan(p PertemuanEmail, tutorID, pelaku uuid.UUID) {
	if tutorID == pelaku || sudahBerakhir(p.JadwalPertemuan, time.Now()) {
		return
	}
	for _, t := range p.Tutor {
		if t.ID == tutorID {
			s.email.Kirim(suratTutorDikeluarkan(p, t))
		}
	}
}

func suratJadwalBaru(p PertemuanEmail, t PenerimaEmail) mailer.Surat {
	return mailer.Surat{
		Kepada:   t.Email,
		Judul:    "Jadwal Pertemuan baru",
		Cuplikan: fmt.Sprintf("%s, %s%s, %d siswa", p.NamaMapel, waktuSingkat(p.JadwalPertemuan), diLokasi(p.Lokasi), len(p.Siswa)),
		Nickname: t.Nickname,
		Isi:      "Kamu baru aja dijadwalkan mengajar.",
		Rincian:  susunRincian(barisJadwal(p), p.Siswa),
		Tombol:   "Lihat pertemuan",
		Tujuan:   fmt.Sprintf("/%s/pertemuan/%s", t.Role, p.ID),
	}
}

func suratJadwalDiubah(lama, baru PertemuanEmail, t PenerimaEmail) mailer.Surat {
	baris := barisJadwal(baru)
	for i, sebelum := range barisJadwal(lama) {
		if sebelum.Nilai != baris[i].Nilai {
			baris[i].Lama = sebelum.Nilai
		}
	}
	return mailer.Surat{
		Kepada:   t.Email,
		Judul:    "Perubahan jadwal pertemuan",
		Cuplikan: fmt.Sprintf("%s jadi %s%s", baru.NamaMapel, waktuSingkat(baru.JadwalPertemuan), diLokasi(baru.Lokasi)),
		Nickname: t.Nickname,
		Isi:      "Jadwal mengajar kamu baru aja diubah.",
		Rincian:  susunRincian(baris, baru.Siswa),
		Tombol:   "Lihat pertemuan",
		Tujuan:   fmt.Sprintf("/%s/pertemuan/%s", t.Role, baru.ID),
	}
}

func suratDibatalkan(p PertemuanEmail, t PenerimaEmail) mailer.Surat {
	s := suratPembatalan(p, t)
	s.Cuplikan = fmt.Sprintf("%s, %s dibatalkan", p.NamaMapel, waktuSingkat(p.JadwalPertemuan))
	s.Isi = "Pertemuan ini dibatalkan."
	return s
}

func suratDihapus(p PertemuanEmail, t PenerimaEmail) mailer.Surat {
	s := suratPembatalan(p, t)
	s.Judul = "Penghapusan jadwal pertemuan"
	s.Cuplikan = fmt.Sprintf("%s, %s dihapus", p.NamaMapel, waktuSingkat(p.JadwalPertemuan))
	s.Isi = "Pertemuan ini dihapus dari jadwal kamu."
	return s
}

func suratTutorDikeluarkan(p PertemuanEmail, t PenerimaEmail) mailer.Surat {
	s := suratPembatalan(p, t)
	s.Cuplikan = fmt.Sprintf("Kamu tidak lagi mengajar %s, %s", p.NamaMapel, waktuSingkat(p.JadwalPertemuan))
	s.Isi = "Kamu tidak lagi mengajar di pertemuan ini."
	return s
}

func suratPembatalan(p PertemuanEmail, t PenerimaEmail) mailer.Surat {
	return mailer.Surat{
		Kepada:   t.Email,
		Judul:    "Pembatalan jadwal pertemuan",
		Nickname: t.Nickname,
		Rincian:  susunRincian(barisJadwal(p), p.Siswa),
		Tombol:   "Lihat jadwal",
		Tujuan:   fmt.Sprintf("/%s/pertemuan", t.Role),
	}
}

func susunRincian(baris []mailer.Baris, siswa []string) []mailer.Baris {
	baris = slices.DeleteFunc(baris, func(b mailer.Baris) bool { return b.Nilai == "" })
	return append(baris, mailer.Baris{
		Label:    "Siswa",
		Nilai:    fmt.Sprintf("%d siswa", len(siswa)),
		Tambahan: ringkasSiswa(siswa),
	})
}

func barisJadwal(p PertemuanEmail) []mailer.Baris {
	return []mailer.Baris{
		{Label: "Mapel", Nilai: p.NamaMapel},
		{Label: "Tanggal", Nilai: mailer.Tanggal(p.Tanggal)},
		{Label: "Jam", Nilai: jamEmail(p.MulaiMenit) + " – " + jamEmail(p.MulaiMenit+int(p.DurasiMenit))},
		{Label: "Lokasi", Nilai: p.Lokasi},
	}
}

func ringkasSiswa(nama []string) string {
	if len(nama) <= maksNamaSiswa {
		return strings.Join(nama, ", ")
	}
	return fmt.Sprintf("%s, dan %d lainnya", strings.Join(nama[:maksNamaSiswa], ", "), len(nama)-maksNamaSiswa)
}

func waktuSingkat(j JadwalPertemuan) string {
	return mailer.TanggalSingkat(j.Tanggal) + " " + jamEmail(j.MulaiMenit)
}

func diLokasi(lokasi string) string {
	if lokasi == "" {
		return ""
	}
	return " di " + lokasi
}

func jamEmail(menit int) string {
	return fmt.Sprintf("%02d.%02d", menit/60, menit%60)
}

func jadwalSama(a, b JadwalPertemuan) bool {
	return a.Tanggal.Equal(b.Tanggal) && a.MulaiMenit == b.MulaiMenit && a.DurasiMenit == b.DurasiMenit
}

func sudahBerakhir(j JadwalPertemuan, sekarang time.Time) bool {
	akhir := time.Date(j.Tanggal.Year(), j.Tanggal.Month(), j.Tanggal.Day(), 0, j.MulaiMenit+int(j.DurasiMenit), 0, 0, zonaWIB)
	return !sekarang.Before(akhir)
}
