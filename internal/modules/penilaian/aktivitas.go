package penilaian

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"bimbelin/internal/helpers/jadwal"
	"bimbelin/internal/helpers/rupiah"
)

type pencatatAktivitas interface {
	Catat(ctx context.Context, userID uuid.UUID, aktivitas string)
}

func aktivitasKehadiran(k KehadiranTersimpan) string {
	kegiatan := "Mengubah"
	if k.PertamaKali {
		kegiatan = "Mengisi"
	}

	var rincian []string
	for _, p := range k.Perubahan {
		rincian = append(rincian, rincianKehadiran(p, k.PertamaKali)...)
	}
	if len(rincian) == 0 {
		if !k.PertamaKali {
			return ""
		}
		rincian = append(rincian, "semua siswa hadir")
	}
	return fmt.Sprintf("%s absensi %s: %s", kegiatan, jadwal.Pertemuan(k.NamaMapel, k.Tanggal, k.MulaiMenit), strings.Join(rincian, ", "))
}

func rincianKehadiran(p PerubahanKehadiran, pertamaKali bool) []string {
	lama := p.Lama
	jadi := "jadi "
	if pertamaKali {
		lama.Hadir, lama.DurasiTambahan = true, 0
		jadi = ""
	}

	var rincian []string
	if p.Baru.Hadir != lama.Hadir {
		status := "tidak hadir"
		if p.Baru.Hadir {
			status = "hadir"
		}
		rincian = append(rincian, fmt.Sprintf("%s %s%s", p.NamaSiswa, jadi, status))
	}
	if !p.Baru.BiayaTambahan.Equal(lama.BiayaTambahan) {
		rincian = append(rincian, fmt.Sprintf("biaya tambahannya dari %s jadi %s", rupiah.Format(lama.BiayaTambahan), rupiah.Format(p.Baru.BiayaTambahan)))
	}
	if p.Baru.Hadir && p.Baru.DurasiTambahan != lama.DurasiTambahan {
		durasi := fmt.Sprintf("dari %d jadi %d menit", lama.DurasiTambahan, p.Baru.DurasiTambahan)
		if pertamaKali {
			durasi = fmt.Sprintf("%d menit", p.Baru.DurasiTambahan)
		}
		rincian = append(rincian, fmt.Sprintf("durasi tambahan %s %s", p.NamaSiswa, durasi))
	}
	return rincian
}
