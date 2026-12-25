package pertemuan

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/platform/optional"
	"bimbelin/internal/platform/pagination"
)

var ErrMapelTidakDitemukan = errors.New("mapel tidak ditemukan")
var ErrMapelNonaktif = errors.New("mapel nonaktif")
var ErrPertemuanTidakDitemukan = errors.New("pertemuan tidak ditemukan")
var ErrPertemuanBatal = errors.New("pertemuan batal")
var ErrPertemuanSelesai = errors.New("pertemuan selesai")
var ErrDokumentasiTidakDitemukan = errors.New("dokumentasi tidak ditemukan")
var ErrBukanPengunggah = errors.New("bukan pengunggah dokumentasi")
var ErrPertemuanSudahAbsensi = errors.New("pertemuan sudah diabsen")
var ErrSiswaMelebihiBatas = errors.New("jumlah siswa melebihi batas")
var ErrTutorMelebihiBatas = errors.New("jumlah tutor melebihi batas")
var ErrSiswaTidakTerdaftar = errors.New("siswa tidak terdaftar di pertemuan")
var ErrSiswaTerakhir = errors.New("siswa terakhir di pertemuan")
var ErrTutorTidakTerdaftar = errors.New("tutor tidak terdaftar di pertemuan")
var ErrTutorTerakhir = errors.New("tutor terakhir di pertemuan")
var ErrBukanTutorPertemuan = errors.New("bukan tutor pertemuan")

type PenyimpananFoto interface {
	Upload(ctx context.Context, key string, body io.Reader, size int64, contentType string) error
	HapusBanyak(ctx context.Context, keys []string) error
	URLSementara(ctx context.Context, key string, ttl time.Duration) (string, error)
}

type DokumentasiMelebihiBatas struct {
	Sudah int64
}

func (e *DokumentasiMelebihiBatas) Error() string {
	return fmt.Sprintf("dokumentasi melebihi batas, sudah ada %d", e.Sudah)
}

type ProgresBelumLengkap struct {
	Kurang []string
}

func (e *ProgresBelumLengkap) Error() string {
	return "progres pertemuan belum lengkap: " + strings.Join(e.Kurang, ", ")
}

type SiswaSudahDitagih struct {
	Nama string
}

func (e *SiswaSudahDitagih) Error() string {
	return fmt.Sprintf("siswa %s sudah masuk tagihan", e.Nama)
}

type SiswaSudahDinilai struct {
	Nama string
}

func (e *SiswaSudahDinilai) Error() string {
	return fmt.Sprintf("siswa %s sudah dinilai", e.Nama)
}

type BiayaMelebihiTarif struct {
	Nama  string
	Tarif decimal.Decimal
}

func (e *BiayaMelebihiTarif) Error() string {
	return fmt.Sprintf("potongan siswa %s melebihi tarif %s", e.Nama, e.Tarif)
}

type HonorMelebihiTotal struct {
	TotalHonor     decimal.Decimal
	TotalPertemuan decimal.Decimal
}

func (e *HonorMelebihiTotal) Error() string {
	return fmt.Sprintf("total honor %s melebihi total pertemuan %s", e.TotalHonor, e.TotalPertemuan)
}

type HonorTutorSudahDiproses struct {
	Nama string
}

func (e *HonorTutorSudahDiproses) Error() string {
	return fmt.Sprintf("honor tutor %s sudah diproses", e.Nama)
}

type TutorSudahMenilai struct {
	Nama string
}

func (e *TutorSudahMenilai) Error() string {
	return fmt.Sprintf("tutor %s sudah memberi penilaian", e.Nama)
}

type TotalHonorMinus struct {
	Nama string
}

func (e *TotalHonorMinus) Error() string {
	return fmt.Sprintf("total honor tutor %s minus", e.Nama)
}

type BiayaSaatTidakHadir struct {
	Nama string
}

func (e *BiayaSaatTidakHadir) Error() string {
	return fmt.Sprintf("siswa %s tidak hadir, biaya tambahan tidak bisa diisi", e.Nama)
}

type TutorSudahAda struct {
	Nama string
}

func (e *TutorSudahAda) Error() string {
	return fmt.Sprintf("tutor %s sudah ada di pertemuan", e.Nama)
}

type SiswaSudahAda struct {
	Nama string
}

func (e *SiswaSudahAda) Error() string {
	return fmt.Sprintf("siswa %s sudah ada di pertemuan", e.Nama)
}

type MateriTidakValid struct {
	ID int64
}

func (e *MateriTidakValid) Error() string {
	return fmt.Sprintf("materi %d tidak ditemukan di mapel pertemuan", e.ID)
}

type MateriNonaktif struct {
	Topik string
}

func (e *MateriNonaktif) Error() string {
	return fmt.Sprintf("materi %s nonaktif", e.Topik)
}

type MateriDipakaiPenilaian struct {
	Topik string
}

func (e *MateriDipakaiPenilaian) Error() string {
	return fmt.Sprintf("materi %s dipakai penilaian", e.Topik)
}

type TutorTidakValid struct {
	ID uuid.UUID
}

func (e *TutorTidakValid) Error() string {
	return fmt.Sprintf("tutor %s tidak terdaftar di mapel atau nonaktif", e.ID)
}

type SiswaTidakDitemukan struct {
	ID uuid.UUID
}

func (e *SiswaTidakDitemukan) Error() string {
	return fmt.Sprintf("siswa %s tidak ditemukan", e.ID)
}

type SiswaNonaktif struct {
	Nama string
}

func (e *SiswaNonaktif) Error() string {
	return fmt.Sprintf("siswa %s nonaktif", e.Nama)
}

type SiswaTanpaTarif struct {
	Nama string
}

func (e *SiswaTanpaTarif) Error() string {
	return fmt.Sprintf("siswa %s belum punya tarif untuk mapel", e.Nama)
}

type JadwalBentrok struct {
	Jenis   string
	Nama    string
	Mulai   string
	Selesai string
}

func (e *JadwalBentrok) Error() string {
	return fmt.Sprintf("jadwal %s %s bentrok %s-%s", e.Jenis, e.Nama, e.Mulai, e.Selesai)
}

type CreatePertemuanRequest struct {
	MapelID     int64        `json:"mapel_id"`
	Siswa       []SiswaInput `json:"siswa"`
	Tutor       []TutorInput `json:"tutor"`
	Tanggal     string       `json:"tanggal"`
	JamMulai    string       `json:"jam_mulai"`
	DurasiMenit int16        `json:"durasi_menit"`
	Lokasi      string       `json:"lokasi"`
	Catatan     string       `json:"catatan"`
}

type SiswaInput struct {
	SiswaID string `json:"siswa_id"`
}

type TutorInput struct {
	TutorID string           `json:"tutor_id"`
	Honor   *decimal.Decimal `json:"honor"`
}

type NewPertemuan struct {
	MapelID     int64
	SiswaIDs    []uuid.UUID
	Tutor       []NewTutor
	Tanggal     time.Time
	MulaiMenit  int
	DurasiMenit int16
	Lokasi      string
	Catatan     *string
	CreatedBy   uuid.UUID
}

type NewTutor struct {
	TutorID uuid.UUID
	Honor   decimal.Decimal
}

type Pertemuan struct {
	ID             uuid.UUID        `json:"id"`
	MapelID        int64            `json:"mapel_id"`
	NamaMapel      string           `json:"nama_mapel"`
	Tanggal        string           `json:"tanggal"`
	JamMulai       string           `json:"jam_mulai"`
	JamSelesai     string           `json:"jam_selesai"`
	DurasiMenit    int16            `json:"durasi_menit"`
	Status         string           `json:"status"`
	Lokasi         string           `json:"lokasi"`
	Catatan        *string          `json:"catatan"`
	TotalPertemuan decimal.Decimal  `json:"total_pertemuan"`
	BagiHasilTutor decimal.Decimal  `json:"bagi_hasil_tutor"`
	BagiHasilOwner decimal.Decimal  `json:"bagi_hasil_owner"`
	Siswa          []PertemuanSiswa `json:"siswa"`
	Tutor          []PertemuanTutor `json:"tutor"`
	CreatedAt      time.Time        `json:"created_at"`
}

type PertemuanSiswa struct {
	ID        uuid.UUID       `json:"id"`
	SiswaID   uuid.UUID       `json:"siswa_id"`
	NamaSiswa string          `json:"nama_siswa"`
	Tarif     decimal.Decimal `json:"tarif"`
}

type PertemuanTutor struct {
	ID        uuid.UUID       `json:"id"`
	TutorID   uuid.UUID       `json:"tutor_id"`
	NamaTutor string          `json:"nama_tutor"`
	Honor     decimal.Decimal `json:"honor"`
}

type ListPertemuanParams struct {
	TanggalDari   string
	TanggalSampai string
	Status        []string
	MapelID       string
	Search        string
	Urutan        string
	Paging        pagination.Params
}

type PertemuanFilter struct {
	TanggalDari   *time.Time
	TanggalSampai *time.Time
	Status        []string
	MapelID       *int64
	Search        *string
	UrutanAsc     bool
	Paging        pagination.Params
}

type PertemuanListItem struct {
	PertemuanID uuid.UUID      `json:"pertemuan_id"`
	Status      string         `json:"status"`
	Catatan     *string        `json:"catatan"`
	MapelID     int64          `json:"mapel_id"`
	NamaMapel   string         `json:"nama_mapel"`
	Lokasi      string         `json:"lokasi"`
	Tanggal     string         `json:"tanggal"`
	JamMulai    string         `json:"jam_mulai"`
	JamSelesai  string         `json:"jam_selesai"`
	DurasiMenit int16          `json:"durasi_menit"`
	Tutor       []TutorRingkas `json:"tutor"`
	Siswa       []SiswaRingkas `json:"siswa"`
}

type TutorRingkas struct {
	TutorID   uuid.UUID `json:"tutor_id"`
	NamaTutor string    `json:"nama_tutor"`
}

type SiswaRingkas struct {
	SiswaID   uuid.UUID `json:"siswa_id"`
	NamaSiswa string    `json:"nama_siswa"`
}

type DetailPertemuan struct {
	Pertemuan   InfoPertemuan       `json:"pertemuan"`
	Progres     Progres             `json:"progres"`
	Siswa       []DetailSiswa       `json:"siswa"`
	Tutor       []DetailTutor       `json:"tutor"`
	Materi      []DetailMateri      `json:"materi"`
	Dokumentasi []DetailDokumentasi `json:"dokumentasi"`
}

type InfoPertemuan struct {
	PertemuanID    uuid.UUID       `json:"pertemuan_id"`
	MapelID        int64           `json:"mapel_id"`
	NamaMapel      string          `json:"nama_mapel"`
	Tanggal        string          `json:"tanggal"`
	JamMulai       string          `json:"jam_mulai"`
	JamSelesai     string          `json:"jam_selesai"`
	DurasiMenit    int16           `json:"durasi_menit"`
	Status         string          `json:"status"`
	Lokasi         string          `json:"lokasi"`
	Catatan        *string         `json:"catatan"`
	TotalPertemuan decimal.Decimal `json:"total_pertemuan"`
	BagiHasilTutor decimal.Decimal `json:"bagi_hasil_tutor"`
	BagiHasilOwner decimal.Decimal `json:"bagi_hasil_owner"`
	DibuatOleh     *Pembuat        `json:"dibuat_oleh"`
	DiperbaruiPada time.Time       `json:"diperbarui_pada"`
}

type Pembuat struct {
	UserID uuid.UUID `json:"user_id"`
	Nama   string    `json:"nama"`
}

type DetailSiswa struct {
	PertemuanSiswaID uuid.UUID       `json:"pertemuan_siswa_id"`
	SiswaID          uuid.UUID       `json:"siswa_id"`
	NamaSiswa        string          `json:"nama_siswa"`
	Kehadiran        bool            `json:"kehadiran"`
	Tarif            decimal.Decimal `json:"tarif"`
	BiayaTambahan    decimal.Decimal `json:"biaya_tambahan"`
	Catatan          *string         `json:"catatan"`
}

type DetailTutor struct {
	PertemuanTutorID uuid.UUID       `json:"pertemuan_tutor_id"`
	TutorID          uuid.UUID       `json:"tutor_id"`
	NamaTutor        string          `json:"nama_tutor"`
	Honor            decimal.Decimal `json:"honor"`
	HonorTambahan    decimal.Decimal `json:"honor_tambahan"`
	TotalHonor       decimal.Decimal `json:"total_honor"`
}

type Aktor struct {
	UserID  uuid.UUID
	IsOwner bool
}

type DetailPertemuanUntukTutor struct {
	Pertemuan   InfoPertemuanUntukTutor `json:"pertemuan"`
	Progres     Progres                 `json:"progres"`
	Siswa       []DetailSiswaUntukTutor `json:"siswa"`
	Tutor       []DetailTutorUntukTutor `json:"tutor"`
	Materi      []DetailMateri          `json:"materi"`
	Dokumentasi []DetailDokumentasi     `json:"dokumentasi"`
}

type InfoPertemuanUntukTutor struct {
	PertemuanID    uuid.UUID `json:"pertemuan_id"`
	MapelID        int64     `json:"mapel_id"`
	NamaMapel      string    `json:"nama_mapel"`
	Tanggal        string    `json:"tanggal"`
	JamMulai       string    `json:"jam_mulai"`
	JamSelesai     string    `json:"jam_selesai"`
	DurasiMenit    int16     `json:"durasi_menit"`
	Status         string    `json:"status"`
	Lokasi         string    `json:"lokasi"`
	Catatan        *string   `json:"catatan"`
	DibuatOleh     *Pembuat  `json:"dibuat_oleh"`
	DiperbaruiPada time.Time `json:"diperbarui_pada"`
}

type DetailSiswaUntukTutor struct {
	PertemuanSiswaID uuid.UUID `json:"pertemuan_siswa_id"`
	SiswaID          uuid.UUID `json:"siswa_id"`
	NamaSiswa        string    `json:"nama_siswa"`
	Kehadiran        bool      `json:"kehadiran"`
	Catatan          *string   `json:"catatan"`
}

type DetailTutorUntukTutor struct {
	PertemuanTutorID uuid.UUID        `json:"pertemuan_tutor_id"`
	TutorID          uuid.UUID        `json:"tutor_id"`
	NamaTutor        string           `json:"nama_tutor"`
	Honor            *decimal.Decimal `json:"honor,omitempty"`
	HonorTambahan    *decimal.Decimal `json:"honor_tambahan,omitempty"`
	TotalHonor       *decimal.Decimal `json:"total_honor,omitempty"`
}

type Progres struct {
	Materi            bool          `json:"materi"`
	KomponenPenilaian JumlahProgres `json:"komponen_penilaian"`
	Absensi           bool          `json:"absensi"`
	AbsensiAt         *time.Time    `json:"absensi_at"`
	PenilaianSiswa    JumlahProgres `json:"penilaian_siswa"`
	Dokumentasi       int64         `json:"dokumentasi"`
}

type JumlahProgres struct {
	Sudah int64 `json:"sudah"`
	Total int64 `json:"total"`
}

type DetailDokumentasi struct {
	DokumentasiID uuid.UUID        `json:"dokumentasi_id"`
	URL           string           `json:"url"`
	Keterangan    *string          `json:"keterangan"`
	Pengunggah    DetailPengunggah `json:"pengunggah"`
	CreatedAt     time.Time        `json:"created_at"`
}

type DetailPengunggah struct {
	UserID uuid.UUID `json:"user_id"`
	Nama   string    `json:"nama"`
}

type UbahStatusRequest struct {
	Status string `json:"status"`
}

type UploadDokumentasiInput struct {
	Foto       []*multipart.FileHeader
	Keterangan []string
}

type FotoBaru struct {
	ID          uuid.UUID
	Key         string
	Isi         io.Reader
	Ukuran      int64
	ContentType string
	Keterangan  string
}

type DetailMateri struct {
	MateriID  int64   `json:"materi_id"`
	Topik     string  `json:"topik"`
	Deskripsi *string `json:"deskripsi"`
	Urutan    int16   `json:"urutan"`
}

type SimpanMateriRequest struct {
	MateriIDs []int64 `json:"materi_ids"`
}

type TambahSiswaRequest struct {
	Siswa []SiswaInput `json:"siswa"`
}

type TambahTutorRequest struct {
	Tutor []TutorInput `json:"tutor"`
}

type UbahSiswaRequest struct {
	BiayaTambahan optional.Value[decimal.Decimal] `json:"biaya_tambahan"`
	Catatan       optional.Value[string]          `json:"catatan"`
}

type UbahSiswa struct {
	PertemuanID      uuid.UUID
	SiswaID          uuid.UUID
	SetBiayaTambahan bool
	BiayaTambahan    decimal.Decimal
	SetCatatan       bool
	Catatan          *string
}

type UbahTutorRequest struct {
	Honor         optional.Value[decimal.Decimal] `json:"honor"`
	HonorTambahan optional.Value[decimal.Decimal] `json:"honor_tambahan"`
}

type UbahTutor struct {
	PertemuanID      uuid.UUID
	TutorID          uuid.UUID
	SetHonor         bool
	Honor            decimal.Decimal
	SetHonorTambahan bool
	HonorTambahan    decimal.Decimal
}
