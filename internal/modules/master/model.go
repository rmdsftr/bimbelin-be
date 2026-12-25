package master

import (
	"bimbelin/internal/platform/optional"
	"bimbelin/internal/platform/pagination"
	"errors"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var ErrDuplicateJenjang = errors.New("nama jenjang sudah ada")
var ErrUrutanTidakValid = errors.New("daftar urutan tidak berisi semua jenjang")
var ErrJenjangTidakDitemukan = errors.New("jenjang tidak ditemukan")
var ErrJenjangDipakai = errors.New("jenjang masih digunakan")
var ErrDuplicateMapel = errors.New("nama mapel sudah ada")
var ErrMapelTidakDitemukan = errors.New("mapel tidak ditemukan")
var ErrMapelNonaktif = errors.New("mapel sudah nonaktif")
var ErrDuplicateMateri = errors.New("topik materi sudah ada")
var ErrMateriTidakDitemukan = errors.New("materi tidak ditemukan")
var ErrTujuanTidakDitemukan = errors.New("tujuan materi tidak ditemukan")
var ErrUrutanTujuanTidakValid = errors.New("daftar urutan tidak berisi semua tujuan materi")
var ErrMateriDipakai = errors.New("materi masih digunakan")
var ErrUrutanMateriTidakValid = errors.New("daftar urutan tidak berisi semua materi")
var ErrRentangKelasBentrok = errors.New("ada siswa di luar rentang kelas baru")
var ErrBukanPengajarMapel = errors.New("bukan pengajar mapel")

type CreateJenjang struct {
	NamaJenjang        string           `json:"nama_jenjang"`
	DefaultTarif       *decimal.Decimal `json:"default_tarif"`
	DefaultDurasiMenit *int16           `json:"default_durasi_menit"`
	KelasMin           *int16           `json:"kelas_min"`
	KelasMax           *int16           `json:"kelas_max"`
}

type Jenjang struct {
	ID                 int64            `json:"id"`
	NamaJenjang        string           `json:"nama_jenjang"`
	Urutan             int16            `json:"urutan"`
	DefaultTarif       *decimal.Decimal `json:"default_tarif"`
	DefaultDurasiMenit *int16           `json:"default_durasi_menit"`
	KelasMin           *int16           `json:"kelas_min"`
	KelasMax           *int16           `json:"kelas_max"`
}

type UpdateJenjang struct {
	NamaJenjang        optional.Value[string]          `json:"nama_jenjang"`
	DefaultTarif       optional.Value[decimal.Decimal] `json:"default_tarif"`
	DefaultDurasiMenit optional.Value[int16]           `json:"default_durasi_menit"`
	KelasMin           optional.Value[int16]           `json:"kelas_min"`
	KelasMax           optional.Value[int16]           `json:"kelas_max"`
}

type UpdateUrutan struct {
	IDs []int64 `json:"ids"`
}

type CreateMapel struct {
	NamaMapel string `json:"nama_mapel"`
}

type UpdateMapel struct {
	NamaMapel string `json:"nama_mapel"`
}

type HapusMapel struct {
	SoftDelete bool `json:"soft_delete"`
}

type Mapel struct {
	ID          int64  `json:"id"`
	NamaMapel   string `json:"nama_mapel"`
	IsActive    bool   `json:"is_active"`
	TotalMateri int64  `json:"total_materi"`
	TotalTutor  int64  `json:"total_tutor"`
}

type CreateMateri struct {
	MapelID   int64    `json:"mapel_id"`
	JenjangID int64    `json:"jenjang_id"`
	Topik     string   `json:"topik"`
	Deskripsi *string  `json:"deskripsi"`
	Tujuan    []string `json:"tujuan"`
}

type TujuanMateri struct {
	ID        int64  `json:"id"`
	Urutan    int16  `json:"urutan"`
	Deskripsi string `json:"deskripsi"`
}

type Materi struct {
	ID          int64          `json:"id"`
	MapelID     int64          `json:"mapel_id"`
	NamaMapel   string         `json:"nama_mapel"`
	JenjangID   int64          `json:"jenjang_id"`
	NamaJenjang string         `json:"nama_jenjang"`
	Topik       string         `json:"topik"`
	Deskripsi   *string        `json:"deskripsi"`
	Urutan      int16          `json:"urutan"`
	IsActive    bool           `json:"is_active"`
	Tujuan      []TujuanMateri `json:"tujuan"`
}

type ListMateriParams struct {
	Jenjang string
	Mapel   string
	Search  string
	Status  string
	Paging  pagination.Params
}

type MapelFilter struct {
	IsActive *bool
	Paging   pagination.Params
}

type MateriFilter struct {
	TutorID  *uuid.UUID
	Jenjang  *string
	Mapel    *string
	Search   *string
	IsActive bool
	Paging   pagination.Params
}

type MapelDuplikat struct {
	ID        int64  `json:"id"`
	NamaMapel string `json:"nama_mapel"`
	IsActive  bool   `json:"is_active"`
}

func (e *MapelDuplikat) Error() string {
	return "nama mapel sudah ada"
}

type UpdateTujuan struct {
	ID        *int64 `json:"id"`
	Deskripsi string `json:"deskripsi"`
}

type UpdateMateri struct {
	Topik     optional.Value[string]         `json:"topik"`
	Deskripsi optional.Value[string]         `json:"deskripsi"`
	Tujuan    optional.Value[[]UpdateTujuan] `json:"tujuan"`
}

type UpdateUrutanMateri struct {
	MapelID   int64   `json:"mapel_id"`
	JenjangID int64   `json:"jenjang_id"`
	IDs       []int64 `json:"ids"`
}

type Aktor struct {
	UserID  uuid.UUID
	IsOwner bool
}
