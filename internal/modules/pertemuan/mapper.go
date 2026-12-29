package pertemuan

import (
	"fmt"

	"github.com/google/uuid"

	"bimbelin/internal/platform/identity"
)

const formatTanggal = "2006-01-02"

func susunPertemuan(p PertemuanDibuat) Pertemuan {
	hasil := Pertemuan{
		ID:             p.ID,
		MapelID:        p.MapelID,
		NamaMapel:      p.NamaMapel,
		Tanggal:        p.Tanggal.Format(formatTanggal),
		JamMulai:       formatJam(p.MulaiMenit),
		JamSelesai:     formatJam(p.MulaiMenit + int(p.DurasiMenit)),
		DurasiMenit:    p.DurasiMenit,
		Status:         p.Status,
		Lokasi:         p.Lokasi,
		Catatan:        p.Catatan,
		TotalPertemuan: p.TotalPertemuan,
		BagiHasilTutor: p.BagiHasilTutor,
		BagiHasilOwner: p.BagiHasilOwner,
		Siswa:          make([]PertemuanSiswa, 0, len(p.Siswa)),
		Tutor:          make([]PertemuanTutor, 0, len(p.Tutor)),
		CreatedAt:      p.CreatedAt,
	}
	for _, s := range p.Siswa {
		hasil.Siswa = append(hasil.Siswa, PertemuanSiswa{ID: s.ID, SiswaID: s.SiswaID, NamaSiswa: s.Nama, Tarif: s.Tarif})
	}
	for _, t := range p.Tutor {
		hasil.Tutor = append(hasil.Tutor, PertemuanTutor{ID: t.ID, TutorID: t.TutorID, NamaTutor: t.Nama, Honor: t.Honor})
	}
	return hasil
}

func susunPertemuanSesuaiRole(a identity.Actor, p PertemuanDibuat) any {
	hasil := susunPertemuan(p)
	if a.IsOwner {
		return hasil
	}
	return pertemuanUntukTutor(hasil)
}

func pertemuanUntukTutor(p Pertemuan) PertemuanUntukTutor {
	hasil := PertemuanUntukTutor{
		ID:          p.ID,
		MapelID:     p.MapelID,
		NamaMapel:   p.NamaMapel,
		Tanggal:     p.Tanggal,
		JamMulai:    p.JamMulai,
		JamSelesai:  p.JamSelesai,
		DurasiMenit: p.DurasiMenit,
		Status:      p.Status,
		Lokasi:      p.Lokasi,
		Catatan:     p.Catatan,
		Siswa:       make([]PertemuanSiswaUntukTutor, 0, len(p.Siswa)),
		CreatedAt:   p.CreatedAt,
	}
	for _, s := range p.Siswa {
		hasil.Siswa = append(hasil.Siswa, PertemuanSiswaUntukTutor{ID: s.ID, SiswaID: s.SiswaID, NamaSiswa: s.NamaSiswa})
	}
	return hasil
}

func susunList(data []RingkasanPertemuan) []PertemuanListItem {
	list := make([]PertemuanListItem, 0, len(data))
	for _, p := range data {
		item := PertemuanListItem{
			PertemuanID: p.ID,
			Status:      p.Status,
			Catatan:     p.Catatan,
			MapelID:     p.MapelID,
			NamaMapel:   p.NamaMapel,
			Lokasi:      p.Lokasi,
			Tanggal:     p.Tanggal.Format(formatTanggal),
			JamMulai:    formatJam(p.MulaiMenit),
			JamSelesai:  formatJam(p.MulaiMenit + int(p.DurasiMenit)),
			DurasiMenit: p.DurasiMenit,
			Tutor:       make([]TutorRingkas, 0, len(p.Tutor)),
			Siswa:       make([]SiswaRingkas, 0, len(p.Siswa)),
		}
		for _, t := range p.Tutor {
			item.Tutor = append(item.Tutor, TutorRingkas{TutorID: t.ID, NamaTutor: t.Nama})
		}
		for _, s := range p.Siswa {
			item.Siswa = append(item.Siswa, SiswaRingkas{SiswaID: s.ID, NamaSiswa: s.Nama})
		}
		list = append(list, item)
	}
	return list
}

func susunDetail(d DataDetail) DetailPertemuan {
	p := d.Pertemuan
	detail := DetailPertemuan{
		Pertemuan: InfoPertemuan{
			PertemuanID:    p.ID,
			MapelID:        p.MapelID,
			NamaMapel:      p.NamaMapel,
			Tanggal:        p.Tanggal.Format(formatTanggal),
			JamMulai:       formatJam(p.MulaiMenit),
			JamSelesai:     formatJam(p.MulaiMenit + int(p.DurasiMenit)),
			DurasiMenit:    p.DurasiMenit,
			Status:         p.Status,
			Lokasi:         p.Lokasi,
			Catatan:        p.Catatan,
			TotalPertemuan: p.TotalPertemuan,
			BagiHasilTutor: p.BagiHasilTutor,
			BagiHasilOwner: p.BagiHasilOwner,
			DiperbaruiPada: p.UpdatedAt,
		},
		Progres:     susunProgres(d.Progres),
		Siswa:       make([]DetailSiswa, 0, len(d.Siswa)),
		Tutor:       make([]DetailTutor, 0, len(d.Tutor)),
		Materi:      susunMateri(d.Materi),
		Dokumentasi: susunDokumentasi(d.Dokumentasi),
	}
	if p.CreatedBy != nil {
		detail.Pertemuan.DibuatOleh = &Pembuat{UserID: *p.CreatedBy, Nama: p.NamaPembuat}
	}

	for _, s := range d.Siswa {
		detail.Siswa = append(detail.Siswa, DetailSiswa{
			PertemuanSiswaID: s.ID,
			SiswaID:          s.SiswaID,
			NamaSiswa:        s.Nama,
			JenjangID:        s.JenjangID,
			Kehadiran:        s.Hadir,
			DurasiTambahan:   s.DurasiTambahan,
			Tarif:            s.Tarif,
			BiayaTambahan:    s.BiayaTambahan,
			Catatan:          s.Catatan,
		})
	}

	for _, t := range d.Tutor {
		detail.Tutor = append(detail.Tutor, DetailTutor{
			PertemuanTutorID: t.ID,
			TutorID:          t.TutorID,
			NamaTutor:        t.Nama,
			Honor:            t.Honor,
			HonorTambahan:    t.HonorTambahan,
			TotalHonor:       t.TotalHonor,
		})
	}
	return detail
}

func susunDetailSesuaiRole(a identity.Actor, d DataDetail) any {
	detail := susunDetail(d)
	if a.IsOwner {
		return detail
	}
	return untukTutor(detail, a.UserID)
}

func untukTutor(d DetailPertemuan, tutorID uuid.UUID) DetailPertemuanUntukTutor {
	p := d.Pertemuan
	hasil := DetailPertemuanUntukTutor{
		Pertemuan: InfoPertemuanUntukTutor{
			PertemuanID:    p.PertemuanID,
			MapelID:        p.MapelID,
			NamaMapel:      p.NamaMapel,
			Tanggal:        p.Tanggal,
			JamMulai:       p.JamMulai,
			JamSelesai:     p.JamSelesai,
			DurasiMenit:    p.DurasiMenit,
			Status:         p.Status,
			Lokasi:         p.Lokasi,
			Catatan:        p.Catatan,
			DibuatOleh:     p.DibuatOleh,
			DiperbaruiPada: p.DiperbaruiPada,
		},
		Progres:     d.Progres,
		Siswa:       make([]DetailSiswaUntukTutor, 0, len(d.Siswa)),
		Tutor:       make([]DetailTutorUntukTutor, 0, len(d.Tutor)),
		Materi:      d.Materi,
		Dokumentasi: d.Dokumentasi,
	}

	for _, sw := range d.Siswa {
		hasil.Siswa = append(hasil.Siswa, DetailSiswaUntukTutor{
			PertemuanSiswaID: sw.PertemuanSiswaID,
			SiswaID:          sw.SiswaID,
			NamaSiswa:        sw.NamaSiswa,
			JenjangID:        sw.JenjangID,
			Kehadiran:        sw.Kehadiran,
			DurasiTambahan:   sw.DurasiTambahan,
			Catatan:          sw.Catatan,
		})
	}

	for _, t := range d.Tutor {
		baris := DetailTutorUntukTutor{
			PertemuanTutorID: t.PertemuanTutorID,
			TutorID:          t.TutorID,
			NamaTutor:        t.NamaTutor,
		}
		if t.TutorID == tutorID {
			tambahan := t.HonorTambahan
			baris.Honor = t.Honor
			baris.HonorTambahan = &tambahan
			baris.TotalHonor = t.TotalHonor
		}
		hasil.Tutor = append(hasil.Tutor, baris)
	}

	return hasil
}

func susunProgres(p DataProgres) Progres {
	return Progres{
		Materi:            p.AdaMateri,
		KomponenPenilaian: JumlahProgres{Sudah: p.SudahKomponen, Total: p.TotalPenilaian},
		Absensi:           p.AbsensiAt != nil,
		AbsensiAt:         p.AbsensiAt,
		PenilaianSiswa:    JumlahProgres{Sudah: p.SudahDinilai, Total: p.TotalPenilaian},
		Dokumentasi:       p.JumlahDokumentasi,
	}
}

func susunMateri(data []DataMateri) []DetailMateri {
	materi := make([]DetailMateri, 0, len(data))
	for _, m := range data {
		materi = append(materi, DetailMateri{
			MateriID:  m.MateriID,
			Topik:     m.Topik,
			Deskripsi: m.Deskripsi,
			Urutan:    m.Urutan,
		})
	}
	return materi
}

func susunDokumentasi(data []DataDokumentasi) []DetailDokumentasi {
	list := make([]DetailDokumentasi, 0, len(data))
	for _, d := range data {
		list = append(list, DetailDokumentasi{
			DokumentasiID: d.ID,
			URL:           d.URL,
			Keterangan:    d.Keterangan,
			Pengunggah:    DetailPengunggah{UserID: d.PengunggahID, Nama: d.NamaPengunggah},
			CreatedAt:     d.CreatedAt,
		})
	}
	return list
}

func formatJam(menit int) string {
	return fmt.Sprintf("%02d:%02d", menit/60, menit%60)
}
