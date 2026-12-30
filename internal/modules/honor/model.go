package honor

import (
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/helpers/pagination"
)

type ListCalonParams struct {
	Search string
	Paging pagination.Params
}

type CalonFilter struct {
	Search *string
	Paging pagination.Params
}

type ListHonorParams struct {
	TanggalDari      string
	TanggalSampai    string
	Status           []string
	StatusPembayaran []string
	Search           string
	Urutan           string
	Paging           pagination.Params
}

type HonorFilter struct {
	TanggalDari      *time.Time
	TanggalSampai    *time.Time
	Status           []string
	StatusPembayaran []string
	Search           *string
	UrutanAsc        bool
	TutorID          *uuid.UUID
	Paging           pagination.Params
}

type HonorBaru struct {
	TutorID           uuid.UUID
	PertemuanTutorIDs []uuid.UUID
	Penyesuaian       decimal.Decimal
	Catatan           *string
	CreatedBy         uuid.UUID
}

type UbahHonor struct {
	ID             uuid.UUID
	SetPenyesuaian bool
	Penyesuaian    decimal.Decimal
	SetCatatan     bool
	Catatan        *string
}

type PembayaranBaru struct {
	HonorID      uuid.UUID
	Jumlah       decimal.Decimal
	TanggalBayar *time.Time
	Catatan      *string
	Bukti        *BuktiBaru
	CreatedBy    uuid.UUID
}

type BuktiBaru struct {
	Key         string
	Isi         io.Reader
	Ukuran      int64
	ContentType string
}

type PembayaranTercatat struct {
	Detail       DetailHonor
	Tutor        PenerimaEmail
	Jumlah       decimal.Decimal
	TanggalBayar time.Time
}

type PenerimaEmail struct {
	ID       uuid.UUID
	Nickname string
	Email    string
	Role     string
	Aktif    bool
}
