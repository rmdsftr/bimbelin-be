package penilaian

import (
	"time"

	"github.com/google/uuid"
)

type PertemuanPenilaianSiswa struct {
	PertemuanSiswaID uuid.UUID        `json:"pertemuan_siswa_id"`
	PertemuanID      uuid.UUID        `json:"pertemuan_id"`
	Tanggal          string           `json:"tanggal"`
	JamMulai         string           `json:"jam_mulai"`
	JamSelesai       string           `json:"jam_selesai"`
	MapelID          int64            `json:"mapel_id"`
	NamaMapel        string           `json:"nama_mapel"`
	SudahDilaporkan  bool             `json:"sudah_dilaporkan"`
	Penilaian        []HasilPenilaian `json:"penilaian"`
}

type HasilPenilaian struct {
	PenilaianID  uuid.UUID         `json:"penilaian_id"`
	TutorID      uuid.UUID         `json:"tutor_id"`
	NamaTutor    string            `json:"nama_tutor"`
	CatatanTutor *string           `json:"catatan_tutor"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
	Materi       []MateriPenilaian `json:"materi"`
}

type MateriPenilaian struct {
	MateriID int64           `json:"materi_id"`
	Topik    string          `json:"topik"`
	Komponen []HasilKomponen `json:"komponen"`
}

type HasilKomponen struct {
	KomponenID   uuid.UUID `json:"komponen_id"`
	Urutan       int16     `json:"urutan"`
	Komponen     string    `json:"komponen"`
	CapaianSiswa *string   `json:"capaian_siswa"`
	Nilai        *int16    `json:"nilai"`
}

type Penilaian struct {
	PenilaianID      uuid.UUID  `json:"penilaian_id"`
	PertemuanSiswaID uuid.UUID  `json:"pertemuan_siswa_id"`
	TutorID          uuid.UUID  `json:"tutor_id"`
	CatatanTutor     *string    `json:"catatan_tutor"`
	Status           string     `json:"status"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	Komponen         []Komponen `json:"komponen"`
}

type Komponen struct {
	KomponenID   uuid.UUID `json:"komponen_id"`
	Urutan       int16     `json:"urutan"`
	MateriID     int64     `json:"materi_id"`
	TopikMateri  string    `json:"topik_materi"`
	Komponen     string    `json:"komponen"`
	CapaianSiswa *string   `json:"capaian_siswa"`
	Nilai        *int16    `json:"nilai"`
}

type SiswaPenilaian struct {
	PertemuanSiswaID uuid.UUID        `json:"pertemuan_siswa_id"`
	SiswaID          uuid.UUID        `json:"siswa_id"`
	NamaSiswa        string           `json:"nama_siswa"`
	Kehadiran        bool             `json:"kehadiran"`
	DurasiTambahan   int16            `json:"durasi_tambahan"`
	Penilaian        []PenilaianSiswa `json:"penilaian"`
}

type PenilaianSiswa struct {
	PenilaianID  uuid.UUID           `json:"penilaian_id"`
	TutorID      uuid.UUID           `json:"tutor_id"`
	NamaTutor    string              `json:"nama_tutor"`
	CatatanTutor *string             `json:"catatan_tutor"`
	Status       string              `json:"status"`
	Komponen     []KomponenPenilaian `json:"komponen"`
}

type KomponenPenilaian struct {
	ID           uuid.UUID `json:"id"`
	PenilaianID  uuid.UUID `json:"penilaian_id"`
	Urutan       int16     `json:"urutan"`
	MateriID     int64     `json:"materi_id"`
	TopikMateri  string    `json:"topik_materi"`
	Komponen     string    `json:"komponen"`
	CapaianSiswa *string   `json:"capaian_siswa"`
	Nilai        *int16    `json:"nilai"`
}
