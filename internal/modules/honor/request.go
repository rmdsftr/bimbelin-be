package honor

import (
	"bimbelin/internal/helpers/optional"

	"github.com/shopspring/decimal"
)

type CreateHonorRequest struct {
	TutorID           string           `json:"tutor_id"`
	PertemuanTutorIDs []string         `json:"pertemuan_tutor_ids"`
	Penyesuaian       *decimal.Decimal `json:"penyesuaian"`
	Catatan           string           `json:"catatan"`
}

type UbahHonorRequest struct {
	Penyesuaian optional.Value[decimal.Decimal] `json:"penyesuaian"`
	Catatan     optional.Value[string]          `json:"catatan"`
}

type UbahStatusHonorRequest struct {
	Status string `json:"status"`
}

type TambahItemRequest struct {
	PertemuanTutorIDs []string `json:"pertemuan_tutor_ids"`
}

type CatatPembayaranRequest struct {
	HonorID      string           `json:"honor_id"`
	Jumlah       *decimal.Decimal `json:"jumlah"`
	TanggalBayar string           `json:"tanggal_bayar"`
	Catatan      string           `json:"catatan"`
}
