package dashboard

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Ringkasan struct {
	JadwalHariIni            int64 `json:"jadwal_hari_ini"`
	JadwalMendatang          int64 `json:"jadwal_mendatang"`
	PertemuanSelesaiBulanIni int64 `json:"pertemuan_selesai_bulan_ini"`
}

type Jadwal struct {
	HariIni   []JadwalItem `json:"hari_ini"`
	Mendatang []JadwalItem `json:"mendatang"`
}

type JadwalItem struct {
	PertemuanID uuid.UUID      `json:"pertemuan_id"`
	Status      string         `json:"status"`
	Tanggal     string         `json:"tanggal"`
	JamMulai    string         `json:"jam_mulai"`
	JamSelesai  string         `json:"jam_selesai"`
	Lokasi      string         `json:"lokasi"`
	Siswa       []SiswaRingkas `json:"siswa"`
}

type SiswaRingkas struct {
	SiswaID   uuid.UUID `json:"siswa_id"`
	NamaSiswa string    `json:"nama_siswa"`
}

type TindakLanjut struct {
	PertemuanBelumSelesai int64 `json:"pertemuan_belum_selesai"`
	PertemuanBelumDitagih int64 `json:"pertemuan_belum_ditagih"`
	HonorBelumDiisi       int64 `json:"honor_belum_diisi"`
	HonorBelumDiproses    int64 `json:"honor_belum_diproses"`
	TagihanDraft          int64 `json:"tagihan_draft"`
	HonorDraft            int64 `json:"honor_draft"`
}

type TindakLanjutTutor struct {
	MateriBelumDiisi      int64 `json:"materi_belum_diisi"`
	AbsensiBelumDiisi     int64 `json:"absensi_belum_diisi"`
	PenilaianBelumLengkap int64 `json:"penilaian_belum_lengkap"`
	DokumentasiBelumAda   int64 `json:"dokumentasi_belum_ada"`
	SiapDiselesaikan      int64 `json:"siap_diselesaikan"`
}

type HonorTutor struct {
	Bulan             string          `json:"bulan"`
	HonorDiterima     decimal.Decimal `json:"honor_diterima"`
	HonorBelumDibayar decimal.Decimal `json:"honor_belum_dibayar"`
}

type Keuangan struct {
	Bulan           string          `json:"bulan"`
	UangMasuk       decimal.Decimal `json:"uang_masuk"`
	UangKeluar      decimal.Decimal `json:"uang_keluar"`
	PendapatanOwner decimal.Decimal `json:"pendapatan_owner"`
	BagiHasilOwner  decimal.Decimal `json:"bagi_hasil_owner"`
	HonorOwner      decimal.Decimal `json:"honor_owner"`
	SisaTagihan     decimal.Decimal `json:"sisa_tagihan"`
	SisaHonor       decimal.Decimal `json:"sisa_honor"`
}

type GrafikBulan struct {
	Bulan      string          `json:"bulan"`
	UangMasuk  decimal.Decimal `json:"uang_masuk"`
	UangKeluar decimal.Decimal `json:"uang_keluar"`
}

type Periode struct {
	Sekarang       time.Time
	HariIni        time.Time
	AwalBulan      time.Time
	AwalBulanDepan time.Time
}
