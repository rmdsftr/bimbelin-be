package tagihan

import (
	"bimbelin/internal/helpers/optional"

	"github.com/shopspring/decimal"
)

type CreateTagihanRequest struct {
	SiswaID           string           `json:"siswa_id"`
	PertemuanSiswaIDs []string         `json:"pertemuan_siswa_ids"`
	Diskon            *decimal.Decimal `json:"diskon"`
	Catatan           string           `json:"catatan"`
}

type UbahStatusTagihanRequest struct {
	Status string `json:"status"`
}

type UbahTagihanRequest struct {
	Diskon  optional.Value[decimal.Decimal] `json:"diskon"`
	Catatan optional.Value[string]          `json:"catatan"`
}

type TambahItemRequest struct {
	PertemuanSiswaIDs []string `json:"pertemuan_siswa_ids"`
}

type CatatPembayaranRequest struct {
	TagihanID    string           `json:"tagihan_id"`
	Jumlah       *decimal.Decimal `json:"jumlah"`
	TanggalBayar string           `json:"tanggal_bayar"`
	Catatan      string           `json:"catatan"`
}
