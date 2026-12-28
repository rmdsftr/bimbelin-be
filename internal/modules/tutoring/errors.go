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
)

type TutorTidakValid struct {
	ID uuid.UUID
}

func (e *TutorTidakValid) Error() string {
	return fmt.Sprintf("akun %s tidak ditemukan atau nonaktif", e.ID)
}

func errorTutor(err error) error {
	if errors.Is(err, ErrTutorTidakDitemukan) {
		return httpx.NotFound("Tutor tidak ditemukan", err)
	}
	return err
}
