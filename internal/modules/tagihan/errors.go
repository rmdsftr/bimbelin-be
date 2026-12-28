package tagihan

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var (
	ErrSiswaTidakDitemukan       = errors.New("siswa tidak ditemukan")
	ErrTagihanTidakDitemukan     = errors.New("tagihan tidak ditemukan")
	ErrTagihanSudahFinal         = errors.New("tagihan sudah final")
	ErrItemTagihanTidakDitemukan = errors.New("item tagihan tidak ditemukan")
	ErrItemTagihanTerakhir       = errors.New("tagihan minimal punya satu item")
	ErrTagihanMasihDraft         = errors.New("tagihan masih draft")
	ErrTagihanSudahLunas         = errors.New("tagihan sudah lunas")
	ErrTanggalBayarMasaDepan     = errors.New("tanggal bayar melebihi hari ini")
	ErrSudahDitagihBersamaan     = errors.New("pertemuan siswa sudah ditagih oleh tagihan lain")
)

type PembayaranMelebihiSisa struct {
	Jumlah decimal.Decimal
	Sisa   decimal.Decimal
}

func (e *PembayaranMelebihiSisa) Error() string {
	return fmt.Sprintf("pembayaran %s melebihi sisa %s", e.Jumlah, e.Sisa)
}

type TanggalBayarSebelumTagihan struct {
	Tanggal string
}

func (e *TanggalBayarSebelumTagihan) Error() string {
	return fmt.Sprintf("tanggal bayar sebelum tanggal tagihan %s", e.Tanggal)
}

type PertemuanSiswaTidakDitemukan struct {
	ID uuid.UUID
}

func (e *PertemuanSiswaTidakDitemukan) Error() string {
	return fmt.Sprintf("pertemuan siswa %s tidak ditemukan", e.ID)
}

type BukanMilikSiswa struct {
	ID        uuid.UUID
	NamaSiswa string
}

func (e *BukanMilikSiswa) Error() string {
	return fmt.Sprintf("pertemuan siswa %s bukan milik siswa %s", e.ID, e.NamaSiswa)
}

type PertemuanBelumSelesai struct {
	NamaMapel string
	Tanggal   string
	Batal     bool
}

func (e *PertemuanBelumSelesai) Error() string {
	return fmt.Sprintf("pertemuan %s tanggal %s belum selesai", e.NamaMapel, e.Tanggal)
}

type SiswaTidakHadir struct {
	NamaSiswa string
	NamaMapel string
	Tanggal   string
}

func (e *SiswaTidakHadir) Error() string {
	return fmt.Sprintf("siswa %s tidak hadir di pertemuan %s tanggal %s", e.NamaSiswa, e.NamaMapel, e.Tanggal)
}

type PertemuanSudahDitagih struct {
	NamaMapel string
	Tanggal   string
}

func (e *PertemuanSudahDitagih) Error() string {
	return fmt.Sprintf("pertemuan %s tanggal %s sudah ditagih", e.NamaMapel, e.Tanggal)
}

type DiskonMelebihiSubtotal struct {
	Diskon   decimal.Decimal
	Subtotal decimal.Decimal
}

func (e *DiskonMelebihiSubtotal) Error() string {
	return fmt.Sprintf("diskon %s melebihi subtotal %s", e.Diskon, e.Subtotal)
}
