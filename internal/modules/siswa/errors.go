package siswa

import (
	"errors"
	"fmt"
)

var (
	ErrNISNSudahTerdaftar    = errors.New("nisn sudah terdaftar")
	ErrJenjangTidakDitemukan = errors.New("jenjang tidak ditemukan")
	ErrSiswaTidakDitemukan   = errors.New("siswa tidak ditemukan")
	ErrSiswaNonaktif         = errors.New("siswa nonaktif")
	ErrSiswaDipakai          = errors.New("siswa sudah punya riwayat")
	ErrMapelTidakDitemukan   = errors.New("mapel tidak ditemukan")
	ErrMapelNonaktif         = errors.New("mapel nonaktif")
	ErrJenjangTidakSesuai    = errors.New("jenjang tidak sesuai dengan jenjang siswa")
	ErrTarifSudahAda         = errors.New("tarif siswa sudah ada")
	ErrTarifTidakDitemukan   = errors.New("tarif siswa tidak ditemukan")
)

type KelasDiLuarRentang struct {
	NamaJenjang string
	Min         int16
	Max         int16
}

func (e *KelasDiLuarRentang) Error() string {
	return fmt.Sprintf("kelas di luar rentang jenjang %s (%d-%d)", e.NamaJenjang, e.Min, e.Max)
}

type SiswaMasihTerjadwal struct {
	NamaMapel string
	Tanggal   string
}

func (e *SiswaMasihTerjadwal) Error() string {
	return fmt.Sprintf("siswa masih terdaftar di pertemuan %s tanggal %s yang masih terjadwal", e.NamaMapel, e.Tanggal)
}
