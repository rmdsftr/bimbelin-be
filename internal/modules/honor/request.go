package honor

import (
	"mime/multipart"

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
	HonorID      string
	Jumlah       *decimal.Decimal
	TanggalBayar string
	Catatan      string
	Bukti        []*multipart.FileHeader
}
