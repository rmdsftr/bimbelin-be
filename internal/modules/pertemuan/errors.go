package pertemuan

import (
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var ErrMapelTidakDitemukan = errors.New("mapel tidak ditemukan")
var ErrMapelNonaktif = errors.New("mapel nonaktif")
var ErrJenjangTidakDitemukan = errors.New("jenjang tidak ditemukan")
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
var ErrHonorBelumDiisi = errors.New("honor tutor belum diisi")
var ErrBukanTutorPertemuan = errors.New("bukan tutor pertemuan")
var ErrTutorLebihDariSatu = errors.New("tutor pertemuan lebih dari satu")
var ErrTanggalLewat = errors.New("tanggal pertemuan sudah lewat")
var ErrLewatTengahMalam = errors.New("pertemuan melewati tengah malam")
var ErrJadwalTerkunci = errors.New("jadwal terkunci karena sudah ada dokumentasi atau absensi")

type SesiBelumMulai struct {
	Tanggal  string
	JamMulai string
}

func (e *SesiBelumMulai) Error() string {
	return fmt.Sprintf("pertemuan baru mulai jam %s tanggal %s", e.JamMulai, e.Tanggal)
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

type MateriSudahAda struct {
	Topik string
}

func (e *MateriSudahAda) Error() string {
	return fmt.Sprintf("materi %s sudah ada", e.Topik)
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

type SiswaBukanAjaran struct {
	Nama string
}

func (e *SiswaBukanAjaran) Error() string {
	return fmt.Sprintf("siswa %s tidak diajar tutor ini di mapel", e.Nama)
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
