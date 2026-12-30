package pertemuan

import (
	"errors"
	"fmt"
	"strings"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/identity"
)

func errorPertemuan(err error) error {
	var siswaTidakAda *SiswaTidakDitemukan
	var siswaNonaktif *SiswaNonaktif
	var tanpaTarif *SiswaTanpaTarif
	var bukanAjaran *SiswaBukanAjaran
	var tutorTidakValid *TutorTidakValid
	var bentrok *JadwalBentrok
	var melebihi *HonorMelebihiTotal
	switch {
	case errors.Is(err, ErrPertemuanTidakDitemukan):
		return httpx.NotFound("Pertemuan tidak ditemukan", err)
	case errors.Is(err, ErrBukanTutorPertemuan):
		return httpx.Forbidden("Kamu bukan tutor pertemuan ini")
	case errors.Is(err, ErrTutorLebihDariSatu):
		return httpx.Forbidden("Tutor pertemuan ini lebih dari satu, hanya owner yang bisa mengubahnya")
	case errors.Is(err, ErrSiswaTidakTerdaftar):
		return httpx.NotFound("Siswa tidak terdaftar di pertemuan ini", err)
	case errors.Is(err, ErrTutorTidakTerdaftar):
		return httpx.NotFound("Tutor tidak terdaftar di pertemuan ini", err)
	case errors.As(err, &siswaTidakAda):
		return httpx.BadRequest(fmt.Sprintf("Siswa dengan id %s tidak ditemukan", siswaTidakAda.ID), err)
	case errors.As(err, &siswaNonaktif):
		return httpx.BadRequest(fmt.Sprintf("Siswa %s sudah nonaktif", siswaNonaktif.Nama), err)
	case errors.As(err, &tanpaTarif):
		return httpx.BadRequest(fmt.Sprintf("Siswa %s belum punya tarif untuk mapel ini", tanpaTarif.Nama), err)
	case errors.As(err, &bukanAjaran):
		return httpx.Forbidden(fmt.Sprintf("%s bukan siswa yang kamu ajar di mapel ini", bukanAjaran.Nama))
	case errors.As(err, &tutorTidakValid):
		return httpx.BadRequest(fmt.Sprintf("Tutor dengan id %s tidak terdaftar di mapel ini atau nonaktif", tutorTidakValid.ID), err)
	case errors.As(err, &melebihi):
		return httpx.BadRequest(fmt.Sprintf("Total honor tutor (%s) melebihi total pertemuan (%s)", melebihi.TotalHonor.StringFixed(2), melebihi.TotalPertemuan.StringFixed(2)), err)
	case errors.As(err, &bentrok):
		return httpx.Conflict(fmt.Sprintf("Jadwal %s %s bentrok dengan pertemuan pukul %s–%s", bentrok.Jenis, bentrok.Nama, bentrok.Mulai, bentrok.Selesai), err)
	}
	return err
}

func errorCreatePertemuan(a identity.Actor, err error) error {
	var melebihi *HonorMelebihiTotal
	var tutorTidakValid *TutorTidakValid
	switch {
	case !a.IsOwner && errors.As(err, &tutorTidakValid):
		return httpx.Forbidden("Kamu tidak terdaftar di mapel ini")
	case errors.Is(err, ErrMapelTidakDitemukan):
		return httpx.BadRequest("Mapel tidak ditemukan", err)
	case errors.Is(err, ErrMapelNonaktif):
		return httpx.BadRequest("Mapel sudah nonaktif", err)
	case errors.As(err, &melebihi):
		return httpx.BadRequest(fmt.Sprintf("Total honor tutor (%s) melebihi total tarif siswa (%s)", melebihi.TotalHonor.StringFixed(2), melebihi.TotalPertemuan.StringFixed(2)), err)
	}
	return errorPertemuan(err)
}

func errorUbahPertemuan(err error) error {
	switch {
	case errors.Is(err, ErrPertemuanSelesai):
		return httpx.BadRequest("Pertemuan yang sudah selesai tidak bisa diedit", err)
	case errors.Is(err, ErrPertemuanBatal):
		return httpx.BadRequest("Pertemuan yang sudah batal tidak bisa diedit", err)
	case errors.Is(err, ErrTanggalLewat):
		return httpx.BadRequest("Tanggal pertemuan tidak boleh sebelum hari ini", err)
	case errors.Is(err, ErrLewatTengahMalam):
		return httpx.BadRequest("Pertemuan tidak boleh melewati tengah malam", err)
	case errors.Is(err, ErrJadwalTerkunci):
		return httpx.BadRequest("Jadwal tidak bisa diubah karena sudah ada dokumentasi atau absensi", err)
	}
	return errorPertemuan(err)
}

func errorUbahStatus(err error) error {
	var kurang *ProgresBelumLengkap
	var dinilai *SiswaSudahDinilai
	var ditagih *SiswaSudahDitagih
	var diproses *HonorTutorSudahDiproses
	switch {
	case errors.Is(err, ErrPertemuanSelesai):
		return httpx.BadRequest("Pertemuan yang sudah selesai tidak bisa diubah statusnya", err)
	case errors.Is(err, ErrPertemuanBatal):
		return httpx.BadRequest("Pertemuan yang sudah batal tidak bisa diubah statusnya", err)
	case errors.As(err, &kurang):
		return httpx.BadRequest("Pertemuan belum bisa diselesaikan: "+strings.Join(kurang.Kurang, ", "), err)
	case errors.As(err, &dinilai):
		return httpx.Conflict(fmt.Sprintf("Siswa %s sudah dinilai, pertemuan tidak bisa dibatalkan", dinilai.Nama), err)
	case errors.As(err, &ditagih):
		return httpx.Conflict(fmt.Sprintf("Siswa %s sudah masuk tagihan, pertemuan tidak bisa dibatalkan", ditagih.Nama), err)
	case errors.As(err, &diproses):
		return httpx.Conflict(fmt.Sprintf("Honor tutor %s sudah diproses, pertemuan tidak bisa dibatalkan", diproses.Nama), err)
	}
	return errorPertemuan(err)
}

func errorHapusPertemuan(err error) error {
	var dinilai *SiswaSudahDinilai
	var ditagih *SiswaSudahDitagih
	var diproses *HonorTutorSudahDiproses
	switch {
	case errors.Is(err, ErrPertemuanSelesai):
		return httpx.BadRequest("Pertemuan yang sudah selesai tidak bisa dihapus", err)
	case errors.Is(err, ErrPertemuanSudahAbsensi):
		return httpx.BadRequest("Pertemuan yang sudah diabsen tidak bisa dihapus", err)
	case errors.As(err, &dinilai):
		return httpx.Conflict(fmt.Sprintf("Siswa %s sudah dinilai, pertemuan tidak bisa dihapus", dinilai.Nama), err)
	case errors.As(err, &ditagih):
		return httpx.Conflict(fmt.Sprintf("Siswa %s sudah masuk tagihan, pertemuan tidak bisa dihapus", ditagih.Nama), err)
	case errors.As(err, &diproses):
		return httpx.Conflict(fmt.Sprintf("Honor tutor %s sudah diproses, pertemuan tidak bisa dihapus", diproses.Nama), err)
	}
	return errorPertemuan(err)
}

func errorSimpanMateri(err error) error {
	var tidakValid *MateriTidakValid
	var nonaktif *MateriNonaktif
	var dipakai *MateriDipakaiPenilaian
	var sudahAda *MateriSudahAda
	switch {
	case errors.Is(err, ErrMapelNonaktif):
		return httpx.BadRequest("Mapel sudah nonaktif, materi baru tidak bisa ditambahkan", err)
	case errors.Is(err, ErrJenjangTidakDitemukan):
		return httpx.BadRequest("Jenjang tidak ditemukan", err)
	case errors.As(err, &sudahAda):
		return httpx.Conflict(fmt.Sprintf("Materi %s sudah ada di bahan ajar jenjang ini, pilih dari daftar", sudahAda.Topik), err)
	case errors.Is(err, ErrPertemuanBatal):
		return httpx.BadRequest("Pertemuan yang sudah batal tidak bisa diubah materinya", err)
	case errors.Is(err, ErrPertemuanSelesai):
		return httpx.BadRequest("Pertemuan yang sudah selesai tidak bisa diubah materinya", err)
	case errors.As(err, &tidakValid):
		return httpx.BadRequest(fmt.Sprintf("Materi dengan id %d tidak ditemukan di mapel pertemuan ini", tidakValid.ID), err)
	case errors.As(err, &nonaktif):
		return httpx.BadRequest(fmt.Sprintf("Materi %s sudah nonaktif", nonaktif.Topik), err)
	case errors.As(err, &dipakai):
		return httpx.Conflict(fmt.Sprintf("Materi %s sudah dipakai di penilaian pertemuan ini, hapus dulu komponen penilaiannya", dipakai.Topik), err)
	}
	return errorPertemuan(err)
}

func errorTambahSiswa(err error) error {
	var sudahAda *SiswaSudahAda
	switch {
	case errors.Is(err, ErrPertemuanBatal):
		return httpx.BadRequest("Pertemuan yang sudah batal tidak bisa ditambah siswanya", err)
	case errors.Is(err, ErrPertemuanSelesai):
		return httpx.BadRequest("Pertemuan yang sudah selesai tidak bisa ditambah siswanya", err)
	case errors.Is(err, ErrPertemuanSudahAbsensi):
		return httpx.BadRequest("Pertemuan yang sudah diabsen tidak bisa ditambah siswanya", err)
	case errors.Is(err, ErrSiswaMelebihiBatas):
		return httpx.BadRequest(fmt.Sprintf("Maksimal %d siswa per pertemuan", maksSiswa), err)
	case errors.As(err, &sudahAda):
		return httpx.Conflict(fmt.Sprintf("Siswa %s sudah ada di pertemuan ini", sudahAda.Nama), err)
	}
	return errorPertemuan(err)
}

func errorUbahSiswa(err error) error {
	var ditagih *SiswaSudahDitagih
	var melebihi *BiayaMelebihiTarif
	var tidakHadir *BiayaSaatTidakHadir
	switch {
	case errors.Is(err, ErrPertemuanBatal):
		return httpx.BadRequest("Pertemuan yang sudah batal tidak bisa diubah siswanya", err)
	case errors.As(err, &ditagih):
		return httpx.Conflict(fmt.Sprintf("Siswa %s sudah masuk tagihan, datanya tidak bisa diubah", ditagih.Nama), err)
	case errors.As(err, &melebihi):
		return httpx.BadRequest(fmt.Sprintf("Potongan biaya siswa %s melebihi tarifnya (%s)", melebihi.Nama, melebihi.Tarif.StringFixed(2)), err)
	case errors.As(err, &tidakHadir):
		return httpx.BadRequest(fmt.Sprintf("Siswa %s tidak hadir, biaya tambahan tidak bisa diisi", tidakHadir.Nama), err)
	}
	return errorPertemuan(err)
}

func errorHapusSiswa(err error) error {
	var ditagih *SiswaSudahDitagih
	var dinilai *SiswaSudahDinilai
	switch {
	case errors.Is(err, ErrPertemuanBatal):
		return httpx.BadRequest("Pertemuan yang sudah batal tidak bisa diubah siswanya", err)
	case errors.Is(err, ErrPertemuanSelesai):
		return httpx.BadRequest("Pertemuan yang sudah selesai tidak bisa dihapus siswanya", err)
	case errors.Is(err, ErrSiswaTerakhir):
		return httpx.BadRequest("Pertemuan minimal harus punya satu siswa", err)
	case errors.As(err, &ditagih):
		return httpx.Conflict(fmt.Sprintf("Siswa %s sudah masuk tagihan, tidak bisa dihapus", ditagih.Nama), err)
	case errors.As(err, &dinilai):
		return httpx.Conflict(fmt.Sprintf("Siswa %s sudah dinilai, tidak bisa dihapus", dinilai.Nama), err)
	}
	return errorPertemuan(err)
}

func errorTambahTutor(err error) error {
	var sudahAda *TutorSudahAda
	switch {
	case errors.Is(err, ErrPertemuanBatal):
		return httpx.BadRequest("Pertemuan yang sudah batal tidak bisa ditambah tutornya", err)
	case errors.Is(err, ErrPertemuanSelesai):
		return httpx.BadRequest("Pertemuan yang sudah selesai tidak bisa ditambah tutornya", err)
	case errors.Is(err, ErrTutorMelebihiBatas):
		return httpx.BadRequest(fmt.Sprintf("Maksimal %d tutor per pertemuan", maksTutor), err)
	case errors.As(err, &sudahAda):
		return httpx.Conflict(fmt.Sprintf("Tutor %s sudah ada di pertemuan ini", sudahAda.Nama), err)
	}
	return errorPertemuan(err)
}

func errorUbahTutor(err error) error {
	var diproses *HonorTutorSudahDiproses
	var minus *TotalHonorMinus
	switch {
	case errors.Is(err, ErrPertemuanBatal):
		return httpx.BadRequest("Pertemuan yang sudah batal tidak bisa diubah honornya", err)
	case errors.Is(err, ErrHonorBelumDiisi):
		return httpx.BadRequest("Isi honor dulu sebelum mengisi honor tambahan", err)
	case errors.As(err, &minus):
		return httpx.BadRequest(fmt.Sprintf("Total honor tutor %s tidak boleh minus", minus.Nama), err)
	case errors.As(err, &diproses):
		return httpx.Conflict(fmt.Sprintf("Honor tutor %s sudah diproses, tidak bisa diubah", diproses.Nama), err)
	}
	return errorPertemuan(err)
}

func errorHapusTutor(err error) error {
	var diproses *HonorTutorSudahDiproses
	var menilai *TutorSudahMenilai
	switch {
	case errors.Is(err, ErrPertemuanBatal):
		return httpx.BadRequest("Pertemuan yang sudah batal tidak bisa diubah tutornya", err)
	case errors.Is(err, ErrPertemuanSelesai):
		return httpx.BadRequest("Pertemuan yang sudah selesai tidak bisa dihapus tutornya", err)
	case errors.Is(err, ErrTutorTerakhir):
		return httpx.BadRequest("Pertemuan minimal harus punya satu tutor", err)
	case errors.As(err, &diproses):
		return httpx.Conflict(fmt.Sprintf("Honor tutor %s sudah diproses, tidak bisa dihapus", diproses.Nama), err)
	case errors.As(err, &menilai):
		return httpx.Conflict(fmt.Sprintf("Tutor %s sudah memberi penilaian di pertemuan ini, tidak bisa dihapus", menilai.Nama), err)
	}
	return errorPertemuan(err)
}

func errorUploadDokumentasi(err error) error {
	var lebih *DokumentasiMelebihiBatas
	var belumMulai *SesiBelumMulai
	switch {
	case errors.As(err, &belumMulai):
		return httpx.BadRequest(fmt.Sprintf("Foto baru bisa diambil mulai jam %s tanggal %s", belumMulai.JamMulai, belumMulai.Tanggal), err)
	case errors.Is(err, ErrPertemuanSelesai):
		return httpx.BadRequest("Pertemuan yang sudah selesai tidak bisa ditambah dokumentasinya", err)
	case errors.Is(err, ErrPertemuanBatal):
		return httpx.BadRequest("Pertemuan yang sudah batal tidak bisa ditambah dokumentasinya", err)
	case errors.As(err, &lebih):
		return httpx.BadRequest(fmt.Sprintf("Dokumentasi maksimal %d foto per pertemuan, sudah ada %d", maksFoto, lebih.Sudah), err)
	}
	return errorPertemuan(err)
}

func errorHapusDokumentasi(err error) error {
	switch {
	case errors.Is(err, ErrDokumentasiTidakDitemukan):
		return httpx.NotFound("Dokumentasi tidak ditemukan", err)
	case errors.Is(err, ErrBukanPengunggah):
		return httpx.Forbidden("Kamu hanya bisa menghapus dokumentasi yang kamu upload sendiri")
	case errors.Is(err, ErrPertemuanSelesai):
		return httpx.BadRequest("Dokumentasi pertemuan yang sudah selesai tidak bisa dihapus", err)
	case errors.Is(err, ErrPertemuanBatal):
		return httpx.BadRequest("Dokumentasi pertemuan yang sudah batal tidak bisa dihapus", err)
	}
	return errorPertemuan(err)
}
