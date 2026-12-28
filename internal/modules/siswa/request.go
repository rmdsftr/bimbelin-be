package siswa

import (
	"bimbelin/internal/helpers/optional"

	"github.com/shopspring/decimal"
)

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

type CreateTarifRequest struct {
	SiswaID   string           `json:"siswa_id"`
	JenjangID int64            `json:"jenjang_id"`
	MapelID   int64            `json:"mapel_id"`
	Tarif     *decimal.Decimal `json:"tarif"`
	Catatan   string           `json:"catatan"`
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

type UbahStatusSiswaRequest struct {
	Status string `json:"status"`
}

type UpdateTarifRequest struct {
	Tarif   optional.Value[decimal.Decimal] `json:"tarif"`
	Catatan optional.Value[string]          `json:"catatan"`
}
