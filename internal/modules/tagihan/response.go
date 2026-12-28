package tagihan

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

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

type SiswaTagihan struct {
	SiswaID   uuid.UUID `json:"siswa_id"`
	NamaSiswa string    `json:"nama_siswa"`
}

type Pembuat struct {
	UserID uuid.UUID `json:"user_id"`
	Nama   string    `json:"nama"`
}
