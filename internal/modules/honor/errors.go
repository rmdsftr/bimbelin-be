package honor

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var (
	ErrTutorTidakDitemukan     = errors.New("tutor tidak ditemukan")
	ErrHonorTidakDitemukan     = errors.New("honor tidak ditemukan")
	ErrSudahDiprosesBersamaan  = errors.New("pertemuan tutor sudah diproses oleh honor lain")
	ErrHonorSudahFinal         = errors.New("honor sudah final")
	ErrItemHonorTidakDitemukan = errors.New("item honor tidak ditemukan")
	ErrItemHonorTerakhir       = errors.New("honor minimal punya satu item")
	ErrHonorMasihDraft         = errors.New("honor masih draft")
	ErrHonorSudahLunas         = errors.New("honor sudah lunas")
	ErrTanggalBayarMasaDepan   = errors.New("tanggal bayar melebihi hari ini")
)

type PembayaranMelebihiSisa struct {
	Jumlah decimal.Decimal
	Sisa   decimal.Decimal
}

func (e *PembayaranMelebihiSisa) Error() string {
	return fmt.Sprintf("pembayaran %s melebihi sisa %s", e.Jumlah, e.Sisa)
}

type TanggalBayarSebelumHonor struct {
	Tanggal string
}

func (e *TanggalBayarSebelumHonor) Error() string {
	return fmt.Sprintf("tanggal bayar sebelum tanggal honor %s", e.Tanggal)
}

type PertemuanTutorTidakDitemukan struct {
	ID uuid.UUID
}

func (e *PertemuanTutorTidakDitemukan) Error() string {
	return fmt.Sprintf("pertemuan tutor %s tidak ditemukan", e.ID)
}

type BukanMilikTutor struct {
	ID        uuid.UUID
	NamaTutor string
}

func (e *BukanMilikTutor) Error() string {
	return fmt.Sprintf("pertemuan tutor %s bukan milik tutor %s", e.ID, e.NamaTutor)
}

type PertemuanBelumSelesai struct {
	NamaMapel string
	Tanggal   string
	Batal     bool
}

func (e *PertemuanBelumSelesai) Error() string {
	return fmt.Sprintf("pertemuan %s tanggal %s belum selesai", e.NamaMapel, e.Tanggal)
}

type PertemuanSudahDiproses struct {
	NamaMapel string
	Tanggal   string
}

func (e *PertemuanSudahDiproses) Error() string {
	return fmt.Sprintf("honor pertemuan %s tanggal %s sudah diproses", e.NamaMapel, e.Tanggal)
}

type HonorBelumDiisi struct {
	NamaMapel string
	Tanggal   string
}

func (e *HonorBelumDiisi) Error() string {
	return fmt.Sprintf("honor pertemuan %s tanggal %s belum diisi", e.NamaMapel, e.Tanggal)
}

type TotalHonorMinus struct {
	Subtotal    decimal.Decimal
	Penyesuaian decimal.Decimal
}

func (e *TotalHonorMinus) Error() string {
	return fmt.Sprintf("total honor minus, subtotal %s penyesuaian %s", e.Subtotal, e.Penyesuaian)
}
