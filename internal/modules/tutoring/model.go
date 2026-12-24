package tutoring

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	"bimbelin/internal/platform/pagination"
)

var ErrMapelTidakDitemukan = errors.New("mapel tidak ditemukan")
var ErrMapelNonaktif = errors.New("mapel sudah nonaktif")
var ErrPengajarTidakTerdaftar = errors.New("pengajar tidak terdaftar di mapel")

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
