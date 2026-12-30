package laporan

import (
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/helpers/pagination"
	"bimbelin/internal/sources/ai"
)

type NarasiSiap struct {
	permintaan ai.Permintaan
	samaran    *samaran
	nilai      []NilaiPertemuan
}

type LaporanBaru struct {
	SiswaID           uuid.UUID
	PeriodeMulai      time.Time
	PeriodeSelesai    time.Time
	PertemuanSiswaIDs []uuid.UUID
	CreatedBy         uuid.UUID
}

type BahanLaporan struct {
	NamaSiswa     string
	NicknameSiswa string
	NamaMapel     string
	Pertemuan     []BahanPertemuan
	Nilai         []NilaiPertemuan
}

type BahanPertemuan struct {
	Tanggal   string
	Penilaian []BahanPenilaian
}

type BahanPenilaian struct {
	NamaTutor     string
	NicknameTutor string
	Catatan       *string
	Materi        []BahanMateri
}

type BahanMateri struct {
	MateriID int64
	Topik    string
	Komponen []BahanKomponen
}

type BahanKomponen struct {
	Komponen string
	Capaian  *string
	Nilai    *int16
}

type ListLaporanParams struct {
	MapelID       string
	Status        string
	TanggalDari   string
	TanggalSampai string
	Urutan        string
	Paging        pagination.Params
}

type LaporanFilter struct {
	MapelID       *int64
	Status        *string
	TanggalDari   *time.Time
	TanggalSampai *time.Time
	UrutanAsc     bool
	Paging        pagination.Params
}

type UbahLaporan struct {
	ID             uuid.UUID
	SetNarasi      bool
	Narasi         string
	PeriodeMulai   *time.Time
	PeriodeSelesai *time.Time
}

type RingkasanLaporan struct {
	NamaSiswa      string
	NamaMapel      string
	PeriodeMulai   time.Time
	PeriodeSelesai time.Time
}

type LaporanDifinalkan struct {
	Detail    DetailLaporan
	Ringkasan RingkasanLaporan
}

type UbahStatusLaporanRequest struct {
	Status string `json:"status"`
}

type DataPDF struct {
	Final           bool
	NamaSiswa       string
	Kelas           int16
	NamaJenjang     string
	Sekolah         string
	NamaMapel       string
	PeriodeMulai    time.Time
	PeriodeSelesai  time.Time
	JumlahPertemuan int64
	Materi          []string
	Nilai           []TitikNilai
	Narasi          string
}

type TitikNilai struct {
	Tanggal time.Time
	Nilai   int32
}

type FilePDF struct {
	Nama string
	Isi  []byte
}
