package tutoring

import (
	"errors"

	"bimbelin/internal/platform/httpx"
)

func errorTutor(err error) error {
	if errors.Is(err, ErrTutorTidakDitemukan) {
		return httpx.NotFound("Tutor tidak ditemukan", err)
	}
	return err
}
