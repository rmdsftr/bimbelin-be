package penilaian

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/platform/pagination"
)

var ErrPertemuanSiswaTidakDitemukan = errors.New("pertemuan siswa tidak ditemukan")
var ErrPertemuanBatal = errors.New("pertemuan batal")
var ErrPertemuanSelesai = errors.New("pertemuan selesai")
var ErrTutorTidakTerdaftar = errors.New("tutor tidak terdaftar di pertemuan")
var ErrPertemuanTidakDitemukan = errors.New("pertemuan tidak ditemukan")
var ErrBukanTutorPertemuan = errors.New("bukan tutor pertemuan")
var ErrPenilaianTidakDitemukan = errors.New("penilaian tidak ditemukan")
var ErrBukanPemilikPenilaian = errors.New("bukan pemilik penilaian")
var ErrPenilaianFinal = errors.New("penilaian sudah final")
var ErrBelumAbsensi = errors.New("pertemuan belum diabsen")
var ErrSiswaTidakHadir = errors.New("siswa tidak hadir")
var ErrSiswaTidakDitemukan = errors.New("siswa tidak ditemukan")

type MateriTidakValid struct {
	ID int64
}

func (e *MateriTidakValid) Error() string {
	return fmt.Sprintf("materi %d tidak ada di materi pertemuan", e.ID)
}

type KomponenMelebihiBatas struct {
	Sudah int64
}

func (e *KomponenMelebihiBatas) Error() string {
	return fmt.Sprintf("komponen melebihi batas, sudah ada %d", e.Sudah)
}

type KomponenTidakValid struct {
	ID uuid.UUID
}

func (e *KomponenTidakValid) Error() string {
	return fmt.Sprintf("komponen %s tidak ada di penilaian", e.ID)
}

type KomponenTidakLengkap struct {
	Kurang int
}

func (e *KomponenTidakLengkap) Error() string {
	return fmt.Sprintf("komponen penilaian belum lengkap, kurang %d", e.Kurang)
}

type SiswaSudahDitagih struct {
	Nama string
}

func (e *SiswaSudahDitagih) Error() string {
	return fmt.Sprintf("siswa %s sudah ditagih", e.Nama)
}

type SiswaTidakTerdaftar struct {
	ID uuid.UUID
}

func (e *SiswaTidakTerdaftar) Error() string {
	return fmt.Sprintf("siswa %s tidak terdaftar di pertemuan", e.ID)
}

type SiswaKurang struct {
	Kurang int
}

func (e *SiswaKurang) Error() string {
	return fmt.Sprintf("siswa pertemuan belum lengkap, kurang %d", e.Kurang)
}

type SiswaSudahDinilai struct {
	Nama string
}

func (e *SiswaSudahDinilai) Error() string {
	return fmt.Sprintf("siswa %s sudah dinilai", e.Nama)
}

type KomponenBelumDibuat struct {
	NamaTutor string
	NamaSiswa string
}

func (e *KomponenBelumDibuat) Error() string {
	return fmt.Sprintf("tutor %s belum membuat komponen penilaian untuk siswa %s", e.NamaTutor, e.NamaSiswa)
}

type Aktor struct {
	UserID  uuid.UUID
	IsOwner bool
}

type CreatePenilaianRequest struct {
	PertemuanSiswaID string          `json:"pertemuan_siswa_id"`
	TutorID          string          `json:"tutor_id"`
	Komponen         []KomponenInput `json:"komponen"`
}

type KomponenInput struct {
	MateriID *int64 `json:"materi_id"`
	Komponen string `json:"komponen"`
}

type NewPenilaian struct {
	PertemuanSiswaID uuid.UUID
	TutorID          uuid.UUID
	Komponen         []NewKomponen
}

type NewKomponen struct {
	MateriID int64
	Komponen string
}

type Penilaian struct {
	PenilaianID      uuid.UUID  `json:"penilaian_id"`
	PertemuanSiswaID uuid.UUID  `json:"pertemuan_siswa_id"`
	TutorID          uuid.UUID  `json:"tutor_id"`
	CatatanTutor     *string    `json:"catatan_tutor"`
	Status           string     `json:"status"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	Komponen         []Komponen `json:"komponen"`
}

type Komponen struct {
	KomponenID   uuid.UUID `json:"komponen_id"`
	Urutan       int16     `json:"urutan"`
	MateriID     int64     `json:"materi_id"`
	TopikMateri  string    `json:"topik_materi"`
	Komponen     string    `json:"komponen"`
	CapaianSiswa *string   `json:"capaian_siswa"`
	Nilai        *int16    `json:"nilai"`
}

type SiswaPenilaian struct {
	PertemuanSiswaID uuid.UUID        `json:"pertemuan_siswa_id"`
	SiswaID          uuid.UUID        `json:"siswa_id"`
	NamaSiswa        string           `json:"nama_siswa"`
	Kehadiran        bool             `json:"kehadiran"`
	Penilaian        []PenilaianSiswa `json:"penilaian"`
}

type PenilaianSiswa struct {
	PenilaianID  uuid.UUID           `json:"penilaian_id"`
	TutorID      uuid.UUID           `json:"tutor_id"`
	NamaTutor    string              `json:"nama_tutor"`
	CatatanTutor *string             `json:"catatan_tutor"`
	Status       string              `json:"status"`
	Komponen     []KomponenPenilaian `json:"komponen"`
}

type KomponenPenilaian struct {
	ID           uuid.UUID `json:"id"`
	PenilaianID  uuid.UUID `json:"penilaian_id"`
	Urutan       int16     `json:"urutan"`
	MateriID     int64     `json:"materi_id"`
	TopikMateri  string    `json:"topik_materi"`
	Komponen     string    `json:"komponen"`
	CapaianSiswa *string   `json:"capaian_siswa"`
	Nilai        *int16    `json:"nilai"`
}

type UbahKomponenRequest struct {
	KomponenIDs []string `json:"komponen_ids"`
}

type SimpanPenilaianRequest struct {
	CatatanTutor *string            `json:"catatan_tutor"`
	Komponen     []IsiKomponenInput `json:"komponen"`
}

type IsiKomponenInput struct {
	KomponenID   string  `json:"komponen_id"`
	CapaianSiswa *string `json:"capaian_siswa"`
	Nilai        *int    `json:"nilai"`
}

type IsiPenilaian struct {
	CatatanTutor *string
	Komponen     []IsiKomponen
}

type IsiKomponen struct {
	ID           uuid.UUID
	CapaianSiswa *string
	Nilai        *int16
}

type SimpanKehadiranRequest struct {
	Kehadiran []KehadiranInput `json:"kehadiran"`
}

type KehadiranInput struct {
	SiswaID     string `json:"siswa_id"`
	StatusHadir *bool  `json:"status_hadir"`
}

type KehadiranSiswa struct {
	SiswaID uuid.UUID
	Hadir   bool
}

type ListPenilaianSiswaParams struct {
	MapelID       string
	TanggalDari   string
	TanggalSampai string
	Urutan        string
	Paging        pagination.Params
}

type PenilaianSiswaFilter struct {
	MapelID       *int64
	TanggalDari   *time.Time
	TanggalSampai *time.Time
	UrutanAsc     bool
	Paging        pagination.Params
}

type PertemuanPenilaianSiswa struct {
	PertemuanSiswaID uuid.UUID        `json:"pertemuan_siswa_id"`
	PertemuanID      uuid.UUID        `json:"pertemuan_id"`
	Tanggal          string           `json:"tanggal"`
	JamMulai         string           `json:"jam_mulai"`
	JamSelesai       string           `json:"jam_selesai"`
	MapelID          int64            `json:"mapel_id"`
	NamaMapel        string           `json:"nama_mapel"`
	SudahDilaporkan  bool             `json:"sudah_dilaporkan"`
	Penilaian        []HasilPenilaian `json:"penilaian"`
}

type HasilPenilaian struct {
	PenilaianID  uuid.UUID         `json:"penilaian_id"`
	TutorID      uuid.UUID         `json:"tutor_id"`
	NamaTutor    string            `json:"nama_tutor"`
	CatatanTutor *string           `json:"catatan_tutor"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
	Materi       []MateriPenilaian `json:"materi"`
}

type MateriPenilaian struct {
	MateriID int64           `json:"materi_id"`
	Topik    string          `json:"topik"`
	Komponen []HasilKomponen `json:"komponen"`
}

type HasilKomponen struct {
	KomponenID   uuid.UUID `json:"komponen_id"`
	Urutan       int16     `json:"urutan"`
	Komponen     string    `json:"komponen"`
	CapaianSiswa *string   `json:"capaian_siswa"`
	Nilai        *int16    `json:"nilai"`
}
