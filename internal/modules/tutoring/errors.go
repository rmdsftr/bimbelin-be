package tutoring

import (
	"bimbelin/internal/platform/httpx"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

var (
	ErrMapelTidakDitemukan      = errors.New("mapel tidak ditemukan")
	ErrMapelNonaktif            = errors.New("mapel sudah nonaktif")
	ErrTutorTidakTerdaftar      = errors.New("tutor tidak terdaftar di mapel")
	ErrTutorSudahPunyaPertemuan = errors.New("tutor sudah punya pertemuan di mapel")
	ErrTutorTidakDitemukan      = errors.New("tutor tidak ditemukan")
	ErrSiswaTidakDitemukan      = errors.New("siswa tidak ditemukan")
	ErrSiswaNonaktif            = errors.New("siswa sudah nonaktif")
	ErrSiswaTanpaTarif          = errors.New("siswa belum punya tarif di mapel")
	ErrBukanTutorSiswa          = errors.New("tutor tidak mengajar siswa di mapel")
)

type TutorTidakValid struct {
	ID uuid.UUID
}

func (e *TutorTidakValid) Error() string {
	return fmt.Sprintf("akun %s tidak ditemukan atau nonaktif", e.ID)
}

type TutorBukanPengajar struct {
	ID uuid.UUID
}

func (e *TutorBukanPengajar) Error() string {
	return fmt.Sprintf("tutor %s tidak mengajar mapel", e.ID)
}

type TutorNonaktif struct {
	Nama string
}

func (e *TutorNonaktif) Error() string {
	return fmt.Sprintf("tutor %s sudah nonaktif", e.Nama)
}

func errorTutor(err error) error {
	if errors.Is(err, ErrTutorTidakDitemukan) {
		return httpx.NotFound("Tutor tidak ditemukan", err)
	}
	return err
}
