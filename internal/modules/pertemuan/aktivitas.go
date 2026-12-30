package pertemuan

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/helpers/jadwal"
	"bimbelin/internal/helpers/rupiah"
)

type pencatatAktivitas interface {
	Catat(ctx context.Context, userID uuid.UUID, aktivitas string)
}

func aktivitasUbahPertemuan(lama, baru PertemuanEmail, catatanBerubah bool) string {
	var lain []string
	if lama.DurasiMenit != baru.DurasiMenit {
		lain = append(lain, "Durasi")
	}
	if lama.Lokasi != baru.Lokasi {
		lain = append(lain, "Lokasi")
	}
	if catatanBerubah {
		lain = append(lain, "Catatan")
	}

	if lama.Tanggal.Equal(baru.Tanggal) && lama.MulaiMenit == baru.MulaiMenit {
		if len(lain) == 0 {
			return ""
		}
		return fmt.Sprintf("Mengubah %s: %s", sebutPertemuan(lama.NamaMapel, lama.JadwalPertemuan), strings.Join(lain, ", "))
	}

	kalimat := fmt.Sprintf("Mengubah jadwal pertemuan %s dari %s jadi %s", lama.NamaMapel, waktuPertemuan(lama.JadwalPertemuan), waktuPertemuan(baru.JadwalPertemuan))
	if len(lain) > 0 {
		kalimat += " beserta " + strings.Join(lain, ", ")
	}
	return kalimat
}

func aktivitasUbahTutor(t TutorUntukUbah, u UbahTutor) string {
	honorBerubah := u.SetHonor && sebutHonor(t.Honor) != sebutHonor(u.Honor)
	tambahanBerubah := u.SetHonorTambahan && !t.HonorTambahan.Equal(u.HonorTambahan)
	honor := fmt.Sprintf("dari %s jadi %s", sebutHonor(t.Honor), sebutHonor(u.Honor))
	tambahan := fmt.Sprintf("dari %s jadi %s", rupiah.Format(t.HonorTambahan), rupiah.Format(u.HonorTambahan))

	switch {
	case honorBerubah && tambahanBerubah:
		return fmt.Sprintf("Mengubah honor %s %s dan honor tambahannya %s", t.Nama, honor, tambahan)
	case honorBerubah:
		return fmt.Sprintf("Mengubah honor %s %s", t.Nama, honor)
	case tambahanBerubah:
		return fmt.Sprintf("Mengubah honor tambahan %s %s", t.Nama, tambahan)
	}
	return ""
}

func aktivitasUbahSiswa(s SiswaUntukUbah, u UbahSiswa) string {
	biayaBerubah := u.SetBiayaTambahan && !s.BiayaTambahan.Equal(u.BiayaTambahan)
	catatanBerubah := u.SetCatatan && teksAtauKosong(s.Catatan) != teksAtauKosong(u.Catatan)
	biaya := fmt.Sprintf("Mengubah biaya tambahan %s dari %s jadi %s", s.Nama, rupiah.Format(s.BiayaTambahan), rupiah.Format(u.BiayaTambahan))

	switch {
	case biayaBerubah && catatanBerubah:
		return biaya + " beserta catatannya"
	case biayaBerubah:
		return biaya
	case catatanBerubah:
		return "Mengubah catatan " + s.Nama
	}
	return ""
}

func sebutPertemuan(mapel string, j JadwalPertemuan) string {
	return jadwal.Pertemuan(mapel, j.Tanggal, j.MulaiMenit)
}

func waktuPertemuan(j JadwalPertemuan) string {
	return jadwal.Waktu(j.Tanggal, j.MulaiMenit)
}

func sebutHonor(honor *decimal.Decimal) string {
	if honor == nil {
		return "belum diisi"
	}
	return rupiah.Format(*honor)
}

func sebutTutorBaru(tutor []TutorBaru) string {
	nama := make([]string, 0, len(tutor))
	for _, t := range tutor {
		if t.Honor == nil {
			nama = append(nama, t.Nama)
			continue
		}
		nama = append(nama, fmt.Sprintf("%s (honor %s)", t.Nama, rupiah.Format(*t.Honor)))
	}
	return strings.Join(nama, ", ")
}

func sebutSiswaBaru(siswa []SiswaBaru) string {
	nama := make([]string, 0, len(siswa))
	for _, s := range siswa {
		nama = append(nama, s.Nama)
	}
	return strings.Join(nama, ", ")
}
