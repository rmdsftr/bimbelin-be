package siswa

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/helpers/pagination"
)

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

type NewTarif struct {
	SiswaID   uuid.UUID
	JenjangID int64
	MapelID   int64
	Tarif     decimal.Decimal
	Catatan   *string
}

type DetailTarif struct {
	NamaSiswa   string
	NamaJenjang string
	NamaMapel   string
	Tarif       decimal.Decimal
	Catatan     *string
}

type UpdateTarif struct {
	ID         uuid.UUID
	SetTarif   bool
	Tarif      decimal.Decimal
	SetCatatan bool
	Catatan    *string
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
