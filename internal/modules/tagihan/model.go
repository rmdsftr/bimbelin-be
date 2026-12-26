package tagihan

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

type CalonTagihanSiswa struct {
	SiswaID         uuid.UUID        `json:"siswa_id"`
	NamaSiswa       string           `json:"nama_siswa"`
	JumlahPertemuan int64            `json:"jumlah_pertemuan"`
	Subtotal        decimal.Decimal  `json:"subtotal"`
	Pertemuan       []CalonPertemuan `json:"pertemuan"`
}

type CalonPertemuan struct {
	PertemuanSiswaID uuid.UUID       `json:"pertemuan_siswa_id"`
	PertemuanID      uuid.UUID       `json:"pertemuan_id"`
	MapelID          int64           `json:"mapel_id"`
	NamaMapel        string          `json:"nama_mapel"`
	Tanggal          string          `json:"tanggal"`
	JamMulai         string          `json:"jam_mulai"`
	JamSelesai       string          `json:"jam_selesai"`
	Tarif            decimal.Decimal `json:"tarif"`
	BiayaTambahan    decimal.Decimal `json:"biaya_tambahan"`
	Jumlah           decimal.Decimal `json:"jumlah"`
}

var ErrSiswaTidakDitemukan = errors.New("siswa tidak ditemukan")
var ErrTagihanTidakDitemukan = errors.New("tagihan tidak ditemukan")
var ErrTagihanSudahFinal = errors.New("tagihan sudah final")
var ErrItemTagihanTidakDitemukan = errors.New("item tagihan tidak ditemukan")
var ErrItemTagihanTerakhir = errors.New("tagihan minimal punya satu item")
var ErrTagihanMasihDraft = errors.New("tagihan masih draft")
var ErrTagihanSudahLunas = errors.New("tagihan sudah lunas")
var ErrTanggalBayarMasaDepan = errors.New("tanggal bayar melebihi hari ini")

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

var ErrSudahDitagihBersamaan = errors.New("pertemuan siswa sudah ditagih oleh tagihan lain")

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

type CreateTagihanRequest struct {
	SiswaID           string           `json:"siswa_id"`
	PertemuanSiswaIDs []string         `json:"pertemuan_siswa_ids"`
	Diskon            *decimal.Decimal `json:"diskon"`
	Catatan           string           `json:"catatan"`
}

type TagihanBaru struct {
	SiswaID           uuid.UUID
	PertemuanSiswaIDs []uuid.UUID
	Diskon            decimal.Decimal
	Catatan           *string
	CreatedBy         uuid.UUID
}

type DetailTagihan struct {
	TagihanID        uuid.UUID           `json:"tagihan_id"`
	Nomor            string              `json:"nomor"`
	Tanggal          string              `json:"tanggal"`
	Status           string              `json:"status"`
	Siswa            SiswaDetailTagihan  `json:"siswa"`
	Subtotal         decimal.Decimal     `json:"subtotal"`
	Diskon           decimal.Decimal     `json:"diskon"`
	Total            decimal.Decimal     `json:"total"`
	Terbayar         decimal.Decimal     `json:"terbayar"`
	Sisa             decimal.Decimal     `json:"sisa"`
	StatusPembayaran string              `json:"status_pembayaran"`
	Catatan          *string             `json:"catatan"`
	DibuatOleh       *Pembuat            `json:"dibuat_oleh"`
	CreatedAt        time.Time           `json:"created_at"`
	UpdatedAt        time.Time           `json:"updated_at"`
	Item             []ItemTagihan       `json:"item"`
	Pembayaran       []PembayaranTagihan `json:"pembayaran"`
}

type SiswaDetailTagihan struct {
	SiswaID   uuid.UUID `json:"siswa_id"`
	NamaSiswa string    `json:"nama_siswa"`
	NamaWali  *string   `json:"nama_wali"`
	NoHPWali  *string   `json:"no_hp_wali"`
	EmailWali *string   `json:"email_wali"`
}

type PembayaranTagihan struct {
	PembayaranID uuid.UUID       `json:"pembayaran_id"`
	TanggalBayar string          `json:"tanggal_bayar"`
	Jumlah       decimal.Decimal `json:"jumlah"`
	Catatan      *string         `json:"catatan"`
	DicatatOleh  *Pembuat        `json:"dicatat_oleh"`
	CreatedAt    time.Time       `json:"created_at"`
}

type SiswaTagihan struct {
	SiswaID   uuid.UUID `json:"siswa_id"`
	NamaSiswa string    `json:"nama_siswa"`
}

type Pembuat struct {
	UserID uuid.UUID `json:"user_id"`
	Nama   string    `json:"nama"`
}

type ItemTagihan struct {
	TagihanItemID    uuid.UUID       `json:"tagihan_item_id"`
	PertemuanSiswaID uuid.UUID       `json:"pertemuan_siswa_id"`
	PertemuanID      uuid.UUID       `json:"pertemuan_id"`
	MapelID          int64           `json:"mapel_id"`
	NamaMapel        string          `json:"nama_mapel"`
	Tanggal          string          `json:"tanggal"`
	JamMulai         string          `json:"jam_mulai"`
	JamSelesai       string          `json:"jam_selesai"`
	Tarif            decimal.Decimal `json:"tarif"`
	BiayaTambahan    decimal.Decimal `json:"biaya_tambahan"`
	Jumlah           decimal.Decimal `json:"jumlah"`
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

type TagihanListItem struct {
	TagihanID        uuid.UUID       `json:"tagihan_id"`
	Nomor            string          `json:"nomor"`
	Tanggal          string          `json:"tanggal"`
	Status           string          `json:"status"`
	Siswa            SiswaTagihan    `json:"siswa"`
	Subtotal         decimal.Decimal `json:"subtotal"`
	Diskon           decimal.Decimal `json:"diskon"`
	Total            decimal.Decimal `json:"total"`
	Terbayar         decimal.Decimal `json:"terbayar"`
	Sisa             decimal.Decimal `json:"sisa"`
	StatusPembayaran string          `json:"status_pembayaran"`
	JumlahItem       int64           `json:"jumlah_item"`
	CreatedAt        time.Time       `json:"created_at"`
}

type UbahStatusTagihanRequest struct {
	Status string `json:"status"`
}

type UbahTagihanRequest struct {
	Diskon  optional.Value[decimal.Decimal] `json:"diskon"`
	Catatan optional.Value[string]          `json:"catatan"`
}

type UbahTagihan struct {
	ID         uuid.UUID
	SetDiskon  bool
	Diskon     decimal.Decimal
	SetCatatan bool
	Catatan    *string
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

type PembayaranBaru struct {
	TagihanID    uuid.UUID
	Jumlah       decimal.Decimal
	TanggalBayar *time.Time
	Catatan      *string
	CreatedBy    uuid.UUID
}
