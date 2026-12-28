package master

import (
	"bimbelin/internal/helpers/optional"

	"github.com/shopspring/decimal"
)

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
