package tutoring

import "github.com/google/uuid"

type HasilTambahTutor struct {
	Ditambahkan    int64 `json:"ditambahkan"`
	SudahTerdaftar int64 `json:"sudah_terdaftar"`
}

type Tutor struct {
	ID        uuid.UUID `json:"id"`
	NamaTutor string    `json:"nama_tutor"`
}

type MapelTutor struct {
	ID         int64   `json:"id"`
	NamaMapel  string  `json:"nama_mapel"`
	IsActive   bool    `json:"is_active"`
	TotalTutor int     `json:"total_tutor"`
	Tutors     []Tutor `json:"tutors"`
}

type PertemuanTutor struct {
	PertemuanID uuid.UUID        `json:"pertemuan_id"`
	Status      string           `json:"status"`
	Catatan     *string          `json:"catatan"`
	MapelID     int64            `json:"mapel_id"`
	NamaMapel   string           `json:"nama_mapel"`
	Lokasi      string           `json:"lokasi"`
	Tanggal     string           `json:"tanggal"`
	JamMulai    string           `json:"jam_mulai"`
	JamSelesai  string           `json:"jam_selesai"`
	DurasiMenit int16            `json:"durasi_menit"`
	Tutor       []TutorPertemuan `json:"tutor"`
	Siswa       []SiswaPertemuan `json:"siswa"`
}

type TutorPertemuan struct {
	TutorID   uuid.UUID `json:"tutor_id"`
	NamaTutor string    `json:"nama_tutor"`
}

type SiswaPertemuan struct {
	SiswaID   uuid.UUID `json:"siswa_id"`
	NamaSiswa string    `json:"nama_siswa"`
}

type MapelPerTutor struct {
	ID          int64  `json:"id"`
	NamaMapel   string `json:"nama_mapel"`
	TotalMateri int64  `json:"total_materi"`
}

type SiswaPerTutor struct {
	SiswaID     uuid.UUID    `json:"siswa_id"`
	NamaSiswa   string       `json:"nama_siswa"`
	Kelas       int16        `json:"kelas"`
	NamaJenjang string       `json:"nama_jenjang"`
	NamaSekolah string       `json:"nama_sekolah"`
	Mapel       []MapelSiswa `json:"mapel"`
}

type CalonSiswa struct {
	SiswaID            uuid.UUID `json:"siswa_id"`
	NamaSiswa          string    `json:"nama_siswa"`
	Kelas              int16     `json:"kelas"`
	JenjangID          int64     `json:"jenjang_id"`
	NamaJenjang        string    `json:"nama_jenjang"`
	DefaultDurasiMenit *int16    `json:"default_durasi_menit"`
}

type MapelSiswa struct {
	MapelID   int64  `json:"mapel_id"`
	NamaMapel string `json:"nama_mapel"`
}
