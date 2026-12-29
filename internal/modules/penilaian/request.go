package penilaian

type CreatePenilaianRequest struct {
	PertemuanSiswaID string          `json:"pertemuan_siswa_id"`
	TutorID          string          `json:"tutor_id"`
	Komponen         []KomponenInput `json:"komponen"`
}

type KomponenInput struct {
	MateriID *int64 `json:"materi_id"`
	Komponen string `json:"komponen"`
}

type SimpanKehadiranRequest struct {
	Kehadiran []KehadiranInput `json:"kehadiran"`
}

type KehadiranInput struct {
	SiswaID        string `json:"siswa_id"`
	StatusHadir    *bool  `json:"status_hadir"`
	DurasiTambahan int    `json:"durasi_tambahan"`
}

type UbahKomponenRequest struct {
	KomponenIDs []string `json:"komponen_ids"`
}

type SimpanPenilaianRequest struct {
	CatatanTutor *string            `json:"catatan_tutor"`
	Komponen     []IsiKomponenInput `json:"komponen"`
}

type IsiKomponenInput struct {
	KomponenID   string  `json:"komponen_id"`
	CapaianSiswa *string `json:"capaian_siswa"`
	Nilai        *int    `json:"nilai"`
}
