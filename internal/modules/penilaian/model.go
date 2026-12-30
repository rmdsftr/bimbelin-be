package penilaian

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/helpers/pagination"
)

type NewPenilaian struct {
	PertemuanSiswaID uuid.UUID
	TutorID          uuid.UUID
	Komponen         []NewKomponen
}

type NewKomponen struct {
	MateriID int64
	Komponen string
}

type IsiPenilaian struct {
	CatatanTutor *string
	Komponen     []IsiKomponen
}

type IsiKomponen struct {
	ID           uuid.UUID
	CapaianSiswa *string
	Nilai        *int16
}

type KehadiranSiswa struct {
	SiswaID        uuid.UUID
	Hadir          bool
	DurasiTambahan int16
}

type IsiKehadiran struct {
	Hadir          bool
	DurasiTambahan int16
	BiayaTambahan  decimal.Decimal
}

type PerubahanKehadiran struct {
	NamaSiswa string
	Lama      IsiKehadiran
	Baru      IsiKehadiran
}

type KehadiranTersimpan struct {
	Siswa       []SiswaPenilaian
	NamaMapel   string
	Tanggal     time.Time
	MulaiMenit  int
	PertamaKali bool
	Perubahan   []PerubahanKehadiran
}

type ListPenilaianSiswaParams struct {
	MapelID       string
	TanggalDari   string
	TanggalSampai string
	Urutan        string
	Paging        pagination.Params
}

type PenilaianSiswaFilter struct {
	MapelID       *int64
	TanggalDari   *time.Time
	TanggalSampai *time.Time
	UrutanAsc     bool
	Paging        pagination.Params
}
