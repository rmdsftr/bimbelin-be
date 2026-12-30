package honor

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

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
	BuktiURL     *string         `json:"bukti_url"`
	DicatatOleh  *Pembuat        `json:"dicatat_oleh"`
	CreatedAt    time.Time       `json:"created_at"`
}

type Pembuat struct {
	UserID uuid.UUID `json:"user_id"`
	Nama   string    `json:"nama"`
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

type TutorHonor struct {
	TutorID   uuid.UUID `json:"tutor_id"`
	NamaTutor string    `json:"nama_tutor"`
}
