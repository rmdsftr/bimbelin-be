package honor

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/platform/optional"
	"bimbelin/internal/platform/pagination"
)

type ListCalonParams struct {
	Search string
	Paging pagination.Params
}

type CalonFilter struct {
	Search *string
	Paging pagination.Params
}

type CalonHonorTutor struct {
	TutorID         uuid.UUID        `json:"tutor_id"`
	NamaTutor       string           `json:"nama_tutor"`
	JumlahPertemuan int64            `json:"jumlah_pertemuan"`
	Subtotal        decimal.Decimal  `json:"subtotal"`
	Pertemuan       []CalonPertemuan `json:"pertemuan"`
}

type CalonPertemuan struct {
	PertemuanTutorID uuid.UUID       `json:"pertemuan_tutor_id"`
	PertemuanID      uuid.UUID       `json:"pertemuan_id"`
	MapelID          int64           `json:"mapel_id"`
	NamaMapel        string          `json:"nama_mapel"`
	Tanggal          string          `json:"tanggal"`
	JamMulai         string          `json:"jam_mulai"`
	JamSelesai       string          `json:"jam_selesai"`
	Honor            decimal.Decimal `json:"honor"`
	HonorTambahan    decimal.Decimal `json:"honor_tambahan"`
	Jumlah           decimal.Decimal `json:"jumlah"`
}

type TutorHonor struct {
	TutorID   uuid.UUID `json:"tutor_id"`
	NamaTutor string    `json:"nama_tutor"`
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

type HonorListItem struct {
	HonorID          uuid.UUID       `json:"honor_id"`
	Nomor            string          `json:"nomor"`
	Tanggal          string          `json:"tanggal"`
	Status           string          `json:"status"`
	Tutor            TutorHonor      `json:"tutor"`
	Subtotal         decimal.Decimal `json:"subtotal"`
	Penyesuaian      decimal.Decimal `json:"penyesuaian"`
	Total            decimal.Decimal `json:"total"`
	Terbayar         decimal.Decimal `json:"terbayar"`
	Sisa             decimal.Decimal `json:"sisa"`
	StatusPembayaran string          `json:"status_pembayaran"`
	JumlahItem       int64           `json:"jumlah_item"`
	CreatedAt        time.Time       `json:"created_at"`
}

var ErrTutorTidakDitemukan = errors.New("tutor tidak ditemukan")
var ErrHonorTidakDitemukan = errors.New("honor tidak ditemukan")
var ErrSudahDiprosesBersamaan = errors.New("pertemuan tutor sudah diproses oleh honor lain")
var ErrHonorSudahFinal = errors.New("honor sudah final")
var ErrItemHonorTidakDitemukan = errors.New("item honor tidak ditemukan")
var ErrItemHonorTerakhir = errors.New("honor minimal punya satu item")
var ErrHonorMasihDraft = errors.New("honor masih draft")
var ErrHonorSudahLunas = errors.New("honor sudah lunas")
var ErrTanggalBayarMasaDepan = errors.New("tanggal bayar melebihi hari ini")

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

type TotalHonorMinus struct {
	Subtotal    decimal.Decimal
	Penyesuaian decimal.Decimal
}

func (e *TotalHonorMinus) Error() string {
	return fmt.Sprintf("total honor minus, subtotal %s penyesuaian %s", e.Subtotal, e.Penyesuaian)
}

type CreateHonorRequest struct {
	TutorID           string           `json:"tutor_id"`
	PertemuanTutorIDs []string         `json:"pertemuan_tutor_ids"`
	Penyesuaian       *decimal.Decimal `json:"penyesuaian"`
	Catatan           string           `json:"catatan"`
}

type HonorBaru struct {
	TutorID           uuid.UUID
	PertemuanTutorIDs []uuid.UUID
	Penyesuaian       decimal.Decimal
	Catatan           *string
	CreatedBy         uuid.UUID
}

type DetailHonor struct {
	HonorID          uuid.UUID         `json:"honor_id"`
	Nomor            string            `json:"nomor"`
	Tanggal          string            `json:"tanggal"`
	Status           string            `json:"status"`
	Tutor            TutorDetailHonor  `json:"tutor"`
	Subtotal         decimal.Decimal   `json:"subtotal"`
	Penyesuaian      decimal.Decimal   `json:"penyesuaian"`
	Total            decimal.Decimal   `json:"total"`
	Terbayar         decimal.Decimal   `json:"terbayar"`
	Sisa             decimal.Decimal   `json:"sisa"`
	StatusPembayaran string            `json:"status_pembayaran"`
	Catatan          *string           `json:"catatan"`
	DibuatOleh       *Pembuat          `json:"dibuat_oleh"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
	Item             []ItemHonor       `json:"item"`
	Pembayaran       []PembayaranHonor `json:"pembayaran"`
}

type TutorDetailHonor struct {
	TutorID    uuid.UUID `json:"tutor_id"`
	NamaTutor  string    `json:"nama_tutor"`
	NoHP       *string   `json:"no_hp"`
	NamaBank   *string   `json:"nama_bank"`
	NoRekening *string   `json:"no_rekening"`
}

type ItemHonor struct {
	HonorItemID      uuid.UUID       `json:"honor_item_id"`
	PertemuanTutorID uuid.UUID       `json:"pertemuan_tutor_id"`
	PertemuanID      uuid.UUID       `json:"pertemuan_id"`
	MapelID          int64           `json:"mapel_id"`
	NamaMapel        string          `json:"nama_mapel"`
	Tanggal          string          `json:"tanggal"`
	JamMulai         string          `json:"jam_mulai"`
	JamSelesai       string          `json:"jam_selesai"`
	Honor            decimal.Decimal `json:"honor"`
	HonorTambahan    decimal.Decimal `json:"honor_tambahan"`
	Jumlah           decimal.Decimal `json:"jumlah"`
}

type PembayaranHonor struct {
	PembayaranID uuid.UUID       `json:"pembayaran_id"`
	TanggalBayar string          `json:"tanggal_bayar"`
	Jumlah       decimal.Decimal `json:"jumlah"`
	Catatan      *string         `json:"catatan"`
	DicatatOleh  *Pembuat        `json:"dicatat_oleh"`
	CreatedAt    time.Time       `json:"created_at"`
}

type Pembuat struct {
	UserID uuid.UUID `json:"user_id"`
	Nama   string    `json:"nama"`
}

type UbahStatusHonorRequest struct {
	Status string `json:"status"`
}

type UbahHonorRequest struct {
	Penyesuaian optional.Value[decimal.Decimal] `json:"penyesuaian"`
	Catatan     optional.Value[string]          `json:"catatan"`
}

type UbahHonor struct {
	ID             uuid.UUID
	SetPenyesuaian bool
	Penyesuaian    decimal.Decimal
	SetCatatan     bool
	Catatan        *string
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

type PembayaranBaru struct {
	HonorID      uuid.UUID
	Jumlah       decimal.Decimal
	TanggalBayar *time.Time
	Catatan      *string
	CreatedBy    uuid.UUID
}

type Aktor struct {
	UserID  uuid.UUID
	IsOwner bool
}
