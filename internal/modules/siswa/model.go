package siswa

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/helpers/optional"
	"bimbelin/internal/helpers/pagination"
)

var ErrNISNSudahTerdaftar = errors.New("nisn sudah terdaftar")
var ErrJenjangTidakDitemukan = errors.New("jenjang tidak ditemukan")
var ErrSiswaTidakDitemukan = errors.New("siswa tidak ditemukan")
var ErrSiswaNonaktif = errors.New("siswa nonaktif")
var ErrSiswaDipakai = errors.New("siswa sudah punya riwayat")
var ErrMapelTidakDitemukan = errors.New("mapel tidak ditemukan")
var ErrMapelNonaktif = errors.New("mapel nonaktif")
var ErrJenjangTidakSesuai = errors.New("jenjang tidak sesuai dengan jenjang siswa")
var ErrTarifSudahAda = errors.New("tarif siswa sudah ada")
var ErrTarifTidakDitemukan = errors.New("tarif siswa tidak ditemukan")

type KelasDiLuarRentang struct {
	NamaJenjang string
	Min         int16
	Max         int16
}

func (e *KelasDiLuarRentang) Error() string {
	return fmt.Sprintf("kelas di luar rentang jenjang %s (%d-%d)", e.NamaJenjang, e.Min, e.Max)
}

type SiswaMasihTerjadwal struct {
	NamaMapel string
	Tanggal   string
}

func (e *SiswaMasihTerjadwal) Error() string {
	return fmt.Sprintf("siswa masih terdaftar di pertemuan %s tanggal %s yang masih terjadwal", e.NamaMapel, e.Tanggal)
}

type CreateSiswaRequest struct {
	NISN      string `json:"nisn"`
	NamaSiswa string `json:"nama_siswa"`
	Nickname  string `json:"nickname"`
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
	Nickname  string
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
	Nickname    string    `json:"nickname"`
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

type CreateTarifRequest struct {
	SiswaID   string           `json:"siswa_id"`
	JenjangID int64            `json:"jenjang_id"`
	MapelID   int64            `json:"mapel_id"`
	Tarif     *decimal.Decimal `json:"tarif"`
	Catatan   string           `json:"catatan"`
}

type NewTarif struct {
	SiswaID   uuid.UUID
	JenjangID int64
	MapelID   int64
	Tarif     decimal.Decimal
	Catatan   *string
}

type TarifSiswa struct {
	ID          uuid.UUID       `json:"id"`
	SiswaID     uuid.UUID       `json:"siswa_id"`
	JenjangID   int64           `json:"jenjang_id"`
	NamaJenjang string          `json:"nama_jenjang"`
	MapelID     int64           `json:"mapel_id"`
	NamaMapel   string          `json:"nama_mapel"`
	Tarif       decimal.Decimal `json:"tarif"`
	Catatan     *string         `json:"catatan"`
}

type TarifSiswaItem struct {
	ID          uuid.UUID       `json:"id"`
	JenjangID   int64           `json:"jenjang_id"`
	NamaJenjang string          `json:"nama_jenjang"`
	MapelID     int64           `json:"mapel_id"`
	NamaMapel   string          `json:"nama_mapel"`
	Tarif       decimal.Decimal `json:"tarif"`
	Catatan     *string         `json:"catatan"`
}

type UpdateTarifRequest struct {
	Tarif   optional.Value[decimal.Decimal] `json:"tarif"`
	Catatan optional.Value[string]          `json:"catatan"`
}

type UpdateTarif struct {
	ID         uuid.UUID
	SetTarif   bool
	Tarif      decimal.Decimal
	SetCatatan bool
	Catatan    *string
}

type UpdateSiswaRequest struct {
	NISN      optional.Value[string] `json:"nisn"`
	NamaSiswa optional.Value[string] `json:"nama_siswa"`
	Nickname  optional.Value[string] `json:"nickname"`
	JenjangID optional.Value[int64]  `json:"jenjang_id"`
	Kelas     optional.Value[int16]  `json:"kelas"`
	Sekolah   optional.Value[string] `json:"sekolah"`
	NamaWali  optional.Value[string] `json:"nama_wali"`
	NoHpWali  optional.Value[string] `json:"no_hp_wali"`
	EmailWali optional.Value[string] `json:"email_wali"`
	Alamat    optional.Value[string] `json:"alamat"`
	Catatan   optional.Value[string] `json:"catatan"`
}

type UpdateSiswa struct {
	ID           uuid.UUID
	SetNISN      bool
	NISN         *string
	SetNamaSiswa bool
	NamaSiswa    string
	SetNickname  bool
	Nickname     string
	SetJenjang   bool
	JenjangID    int64
	SetKelas     bool
	Kelas        int16
	SetSekolah   bool
	Sekolah      string
	SetNamaWali  bool
	NamaWali     *string
	SetNoHpWali  bool
	NoHpWali     *string
	SetEmailWali bool
	EmailWali    *string
	SetAlamat    bool
	Alamat       *string
	SetCatatan   bool
	Catatan      *string
}

type UbahStatusSiswaRequest struct {
	Status string `json:"status"`
}
