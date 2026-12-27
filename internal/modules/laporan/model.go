package laporan

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/helpers/optional"
	"bimbelin/internal/helpers/pagination"
	"bimbelin/internal/sources/ai"
)

var ErrSiswaTidakDitemukan = errors.New("siswa tidak ditemukan")
var ErrSudahDilaporkanBersamaan = errors.New("pertemuan siswa sudah masuk laporan lain")
var ErrLaporanTidakDitemukan = errors.New("laporan tidak ditemukan")
var ErrLaporanSudahFinal = errors.New("laporan sudah final")
var ErrLaporanBelumFinal = errors.New("laporan belum final")
var ErrPeriodeTerbalik = errors.New("periode mulai setelah periode selesai")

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

type PertemuanDiLuarPeriode struct {
	NamaMapel string
	Tanggal   string
}

func (e *PertemuanDiLuarPeriode) Error() string {
	return fmt.Sprintf("pertemuan %s tanggal %s di luar periode laporan", e.NamaMapel, e.Tanggal)
}

type PertemuanBelumDinilai struct {
	NamaMapel string
	Tanggal   string
}

func (e *PertemuanBelumDinilai) Error() string {
	return fmt.Sprintf("pertemuan %s tanggal %s belum punya penilaian", e.NamaMapel, e.Tanggal)
}

type PertemuanSudahDilaporkan struct {
	NamaMapel string
	Tanggal   string
}

func (e *PertemuanSudahDilaporkan) Error() string {
	return fmt.Sprintf("pertemuan %s tanggal %s sudah masuk laporan lain", e.NamaMapel, e.Tanggal)
}

type MapelBerbeda struct {
	MapelA string
	MapelB string
}

func (e *MapelBerbeda) Error() string {
	return fmt.Sprintf("mapel berbeda: %s dan %s", e.MapelA, e.MapelB)
}

type NarasiRequest struct {
	SiswaID           string   `json:"siswa_id"`
	PeriodeMulai      string   `json:"periode_mulai"`
	PeriodeSelesai    string   `json:"periode_selesai"`
	PertemuanSiswaIDs []string `json:"pertemuan_siswa_ids"`
}

type CreateLaporanRequest struct {
	NarasiRequest
	Narasi string `json:"narasi"`
}

type PotonganNarasi struct {
	Teks string `json:"teks"`
}

type NarasiAI struct {
	Narasi string `json:"narasi"`
}

type NarasiSiap struct {
	permintaan ai.Permintaan
	samaran    *samaran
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

type DetailLaporan struct {
	LaporanID      uuid.UUID          `json:"laporan_id"`
	Siswa          SiswaLaporan       `json:"siswa"`
	MapelID        int64              `json:"mapel_id"`
	NamaMapel      string             `json:"nama_mapel"`
	PeriodeMulai   string             `json:"periode_mulai"`
	PeriodeSelesai string             `json:"periode_selesai"`
	Status         string             `json:"status"`
	Narasi         string             `json:"narasi"`
	DibuatOleh     *Pembuat           `json:"dibuat_oleh"`
	CreatedAt      time.Time          `json:"created_at"`
	Pertemuan      []PertemuanLaporan `json:"pertemuan"`
}

type SiswaLaporan struct {
	SiswaID   uuid.UUID `json:"siswa_id"`
	NamaSiswa string    `json:"nama_siswa"`
}

type PertemuanLaporan struct {
	PertemuanSiswaID uuid.UUID `json:"pertemuan_siswa_id"`
	PertemuanID      uuid.UUID `json:"pertemuan_id"`
	Tanggal          string    `json:"tanggal"`
	JamMulai         string    `json:"jam_mulai"`
	JamSelesai       string    `json:"jam_selesai"`
}

type Pembuat struct {
	UserID uuid.UUID `json:"user_id"`
	Nama   string    `json:"nama"`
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

type UbahLaporanRequest struct {
	Narasi         optional.Value[string] `json:"narasi"`
	PeriodeMulai   optional.Value[string] `json:"periode_mulai"`
	PeriodeSelesai optional.Value[string] `json:"periode_selesai"`
}

type UbahLaporan struct {
	ID             uuid.UUID
	SetNarasi      bool
	Narasi         string
	PeriodeMulai   *time.Time
	PeriodeSelesai *time.Time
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
	Narasi          string
}

type FilePDF struct {
	Nama string
	Isi  []byte
}
