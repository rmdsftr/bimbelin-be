package tagihan

import (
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

type TagihanBaru struct {
	SiswaID           uuid.UUID
	PertemuanSiswaIDs []uuid.UUID
	Diskon            decimal.Decimal
	Catatan           *string
	CreatedBy         uuid.UUID
}

type ListTagihanParams struct {
	TanggalDari      string
	TanggalSampai    string
	Status           []string
	StatusPembayaran []string
	Search           string
	Urutan           string
	Paging           pagination.Params
}

type TagihanFilter struct {
	TanggalDari      *time.Time
	TanggalSampai    *time.Time
	Status           []string
	StatusPembayaran []string
	Search           *string
	UrutanAsc        bool
	SiswaID          *uuid.UUID
	Paging           pagination.Params
}

type UbahTagihan struct {
	ID         uuid.UUID
	SetDiskon  bool
	Diskon     decimal.Decimal
	SetCatatan bool
	Catatan    *string
}

type PembayaranBaru struct {
	TagihanID    uuid.UUID
	Jumlah       decimal.Decimal
	TanggalBayar *time.Time
	Catatan      *string
	CreatedBy    uuid.UUID
}
