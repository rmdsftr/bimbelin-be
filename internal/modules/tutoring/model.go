package tutoring

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/helpers/pagination"
)

var ErrMapelTidakDitemukan = errors.New("mapel tidak ditemukan")
var ErrMapelNonaktif = errors.New("mapel sudah nonaktif")
var ErrTutorTidakTerdaftar = errors.New("tutor tidak terdaftar di mapel")
var ErrTutorSudahPunyaPertemuan = errors.New("tutor sudah punya pertemuan di mapel")
var ErrTutorTidakDitemukan = errors.New("tutor tidak ditemukan")

type TutorTidakValid struct {
	ID uuid.UUID
}

func (e *TutorTidakValid) Error() string {
	return fmt.Sprintf("akun %s tidak ditemukan atau nonaktif", e.ID)
}

type TambahTutorMapelRequest struct {
	MapelID int64    `json:"mapel_id"`
	UserIDs []string `json:"user_ids"`
}

type HasilTambahTutor struct {
	Ditambahkan    int64 `json:"ditambahkan"`
	SudahTerdaftar int64 `json:"sudah_terdaftar"`
}

type ListTutorMapelParams struct {
	Search  string
	Status  string
	MapelID string
	Paging  pagination.Params
}

type TutorMapelFilter struct {
	Search   *string
	IsActive *bool
	MapelID  *int64
	Paging   pagination.Params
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

type ListPertemuanTutorParams struct {
	TanggalDari   string
	TanggalSampai string
	Status        []string
	MapelID       string
	Search        string
	Urutan        string
	Paging        pagination.Params
}

type PertemuanTutorFilter struct {
	TutorID       uuid.UUID
	TanggalDari   *time.Time
	TanggalSampai *time.Time
	Status        []string
	MapelID       *int64
	Search        *string
	UrutanAsc     bool
	Paging        pagination.Params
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

type SiswaTutorFilter struct {
	TutorID uuid.UUID
	Search  *string
	MapelID *int64
	Jenjang *string
	Paging  pagination.Params
}

type SiswaPerTutor struct {
	SiswaID     uuid.UUID    `json:"siswa_id"`
	NamaSiswa   string       `json:"nama_siswa"`
	Kelas       int16        `json:"kelas"`
	NamaJenjang string       `json:"nama_jenjang"`
	NamaSekolah string       `json:"nama_sekolah"`
	Mapel       []MapelSiswa `json:"mapel"`
}

type MapelSiswa struct {
	MapelID   int64  `json:"mapel_id"`
	NamaMapel string `json:"nama_mapel"`
}
