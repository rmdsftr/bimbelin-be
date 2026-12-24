package siswa

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/platform/pagination"
)

var ErrNISNSudahTerdaftar = errors.New("nisn sudah terdaftar")
var ErrJenjangTidakDitemukan = errors.New("jenjang tidak ditemukan")
var ErrSiswaTidakDitemukan = errors.New("siswa tidak ditemukan")

type KelasDiLuarRentang struct {
	NamaJenjang string
	Min         int16
	Max         int16
}

func (e *KelasDiLuarRentang) Error() string {
	return fmt.Sprintf("kelas di luar rentang jenjang %s (%d-%d)", e.NamaJenjang, e.Min, e.Max)
}

type CreateSiswaRequest struct {
	NISN      string `json:"nisn"`
	NamaSiswa string `json:"nama_siswa"`
	JenjangID int64  `json:"jenjang_id"`
	Kelas     int16  `json:"kelas"`
	Sekolah   string `json:"sekolah"`
	NamaWali  string `json:"nama_wali"`
	NoHpWali  string `json:"no_hp_wali"`
	EmailWali string `json:"email_wali"`
	Alamat    string `json:"alamat"`
	Catatan   string `json:"catatan"`
}

type NewSiswa struct {
	NISN      *string
	NamaSiswa string
	JenjangID int64
	Kelas     int16
	Sekolah   string
	NamaWali  *string
	NoHpWali  *string
	EmailWali *string
	Alamat    *string
	Catatan   *string
}

type Siswa struct {
	ID          uuid.UUID `json:"id"`
	NISN        *string   `json:"nisn"`
	NamaSiswa   string    `json:"nama_siswa"`
	JenjangID   int64     `json:"jenjang_id"`
	NamaJenjang string    `json:"nama_jenjang"`
	Kelas       int16     `json:"kelas"`
	Sekolah     string    `json:"sekolah"`
	NamaWali    *string   `json:"nama_wali"`
	NoHpWali    *string   `json:"no_hp_wali"`
	EmailWali   *string   `json:"email_wali"`
	Alamat      *string   `json:"alamat"`
	Catatan     *string   `json:"catatan"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ListSiswaParams struct {
	Search  string
	Status  string
	Jenjang string
	Paging  pagination.Params
}

type SiswaFilter struct {
	Search   *string
	Jenjang  *string
	IsActive *bool
	Paging   pagination.Params
}

type SiswaListItem struct {
	ID          uuid.UUID `json:"id"`
	NamaSiswa   string    `json:"nama_siswa"`
	NamaJenjang string    `json:"nama_jenjang"`
	Kelas       int16     `json:"kelas"`
	Sekolah     string    `json:"sekolah"`
	Status      string    `json:"status"`
}

type RingkasanSiswa struct {
	TotalSiswa      int64 `json:"total_siswa"`
	TotalSiswaAktif int64 `json:"total_siswa_aktif"`
	TotalSekolah    int64 `json:"total_sekolah"`
}
