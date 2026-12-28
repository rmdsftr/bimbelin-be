package penilaian

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

var (
	ErrPertemuanSiswaTidakDitemukan = errors.New("pertemuan siswa tidak ditemukan")
	ErrPertemuanBatal               = errors.New("pertemuan batal")
	ErrPertemuanSelesai             = errors.New("pertemuan selesai")
	ErrTutorTidakTerdaftar          = errors.New("tutor tidak terdaftar di pertemuan")
	ErrPertemuanTidakDitemukan      = errors.New("pertemuan tidak ditemukan")
	ErrBukanTutorPertemuan          = errors.New("bukan tutor pertemuan")
	ErrPenilaianTidakDitemukan      = errors.New("penilaian tidak ditemukan")
	ErrBukanPemilikPenilaian        = errors.New("bukan pemilik penilaian")
	ErrPenilaianFinal               = errors.New("penilaian sudah final")
	ErrBelumAbsensi                 = errors.New("pertemuan belum diabsen")
	ErrSiswaTidakHadir              = errors.New("siswa tidak hadir")
	ErrSiswaTidakDitemukan          = errors.New("siswa tidak ditemukan")
)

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
