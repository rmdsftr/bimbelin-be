package laporan

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

var (
	ErrSiswaTidakDitemukan      = errors.New("siswa tidak ditemukan")
	ErrSudahDilaporkanBersamaan = errors.New("pertemuan siswa sudah masuk laporan lain")
	ErrLaporanTidakDitemukan    = errors.New("laporan tidak ditemukan")
	ErrLaporanSudahFinal        = errors.New("laporan sudah final")
	ErrLaporanBelumFinal        = errors.New("laporan belum final")
	ErrPeriodeTerbalik          = errors.New("periode mulai setelah periode selesai")
)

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
