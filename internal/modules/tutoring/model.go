package tutoring

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/platform/pagination"
)

var ErrMapelTidakDitemukan = errors.New("mapel tidak ditemukan")
var ErrMapelNonaktif = errors.New("mapel sudah nonaktif")
var ErrPengajarTidakTerdaftar = errors.New("pengajar tidak terdaftar di mapel")
var ErrPengajarTidakDitemukan = errors.New("pengajar tidak ditemukan")

type PengajarTidakValid struct {
	ID uuid.UUID
}

func (e *PengajarTidakValid) Error() string {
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

type Pengajar struct {
	ID        uuid.UUID `json:"id"`
	NamaTutor string    `json:"nama_tutor"`
}

type MapelTutor struct {
	ID         int64      `json:"id"`
	NamaMapel  string     `json:"nama_mapel"`
	IsActive   bool       `json:"is_active"`
	TotalTutor int        `json:"total_tutor"`
	Tutors     []Pengajar `json:"tutors"`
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
	PertemuanID uuid.UUID           `json:"pertemuan_id"`
	Status      string              `json:"status"`
	Catatan     *string             `json:"catatan"`
	MapelID     int64               `json:"mapel_id"`
	NamaMapel   string              `json:"nama_mapel"`
	Lokasi      string              `json:"lokasi"`
	Tanggal     string              `json:"tanggal"`
	JamMulai    string              `json:"jam_mulai"`
	JamSelesai  string              `json:"jam_selesai"`
	DurasiMenit int16               `json:"durasi_menit"`
	Tutor       []PengajarPertemuan `json:"tutor"`
	Siswa       []SiswaPertemuan    `json:"siswa"`
}

type PengajarPertemuan struct {
	TutorID   uuid.UUID `json:"tutor_id"`
	NamaTutor string    `json:"nama_tutor"`
}

type SiswaPertemuan struct {
	SiswaID   uuid.UUID `json:"siswa_id"`
	NamaSiswa string    `json:"nama_siswa"`
}

type MapelPengajar struct {
	ID          int64  `json:"id"`
	NamaMapel   string `json:"nama_mapel"`
	TotalMateri int64  `json:"total_materi"`
}
