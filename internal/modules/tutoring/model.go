package tutoring

import (
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/helpers/pagination"
)

type PerubahanTutor struct {
	NamaMapel string
	NamaTutor []string
}

type SiswaTutorBaru struct {
	SiswaID  uuid.UUID
	MapelID  int64
	TutorIDs []uuid.UUID
}

type PerubahanSiswaTutor struct {
	NamaSiswa string
	NamaMapel string
	NamaTutor []string
}

type ListTutorMapelParams struct {
	Search  string
	Status  string
	MapelID string
	Paging  pagination.Params
}

type TutorMapelFilter struct {
	Search   *string
	IsActive *bool
	MapelID  *int64
	Paging   pagination.Params
}

type ListPertemuanTutorParams struct {
	TanggalDari   string
	TanggalSampai string
	Status        []string
	MapelID       string
	Search        string
	Urutan        string
	Paging        pagination.Params
}

type PertemuanTutorFilter struct {
	TutorID       uuid.UUID
	TanggalDari   *time.Time
	TanggalSampai *time.Time
	Status        []string
	MapelID       *int64
	Search        *string
	UrutanAsc     bool
	Paging        pagination.Params
}

type CalonSiswaFilter struct {
	TutorID uuid.UUID
	MapelID int64
	Search  *string
	Paging  pagination.Params
}

type SiswaTutorFilter struct {
	TutorID uuid.UUID
	Search  *string
	MapelID *int64
	Jenjang *string
	Paging  pagination.Params
}
