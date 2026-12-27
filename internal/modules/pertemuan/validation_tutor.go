package pertemuan

import (
	"fmt"
	"strings"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
)

func validasiTutor(input []TutorInput) ([]NewTutor, error) {
	if len(input) == 0 {
		return nil, httpx.BadRequest("Tutor wajib dipilih", nil)
	}
	if len(input) > maksTutor {
		return nil, httpx.BadRequest(fmt.Sprintf("Maksimal %d tutor per pertemuan", maksTutor), nil)
	}

	tutor := make([]NewTutor, 0, len(input))
	seen := make(map[uuid.UUID]struct{}, len(input))
	for i, t := range input {
		id, err := uuid.Parse(strings.TrimSpace(t.TutorID))
		if err != nil {
			return nil, httpx.BadRequest(fmt.Sprintf("Id tutor ke-%d tidak valid", i+1), err)
		}
		if _, ok := seen[id]; ok {
			return nil, httpx.BadRequest(fmt.Sprintf("Tutor dengan id %s dikirim lebih dari sekali", id), nil)
		}
		seen[id] = struct{}{}

		if t.Honor == nil {
			return nil, httpx.BadRequest(fmt.Sprintf("Honor tutor ke-%d wajib diisi", i+1), nil)
		}
		honor := *t.Honor
		if honor.IsNegative() {
			return nil, httpx.BadRequest(fmt.Sprintf("Honor tutor ke-%d tidak boleh negatif", i+1), nil)
		}
		if !honor.Equal(honor.Round(2)) {
			return nil, httpx.BadRequest(fmt.Sprintf("Honor tutor ke-%d maksimal 2 angka di belakang koma", i+1), nil)
		}
		if honor.GreaterThanOrEqual(batasNominal) {
			return nil, httpx.BadRequest(fmt.Sprintf("Honor tutor ke-%d melebihi batas maksimal", i+1), nil)
		}

		tutor = append(tutor, NewTutor{TutorID: id, Honor: honor})
	}
	return tutor, nil
}

func validasiUbahTutor(id, tutorID uuid.UUID, body UbahTutorRequest) (UbahTutor, error) {
	if !body.Honor.Set && !body.HonorTambahan.Set {
		return UbahTutor{}, httpx.BadRequest("Tidak ada data yang diubah", nil)
	}

	u := UbahTutor{PertemuanID: id, TutorID: tutorID}

	if body.Honor.Set {
		if body.Honor.Null {
			return UbahTutor{}, httpx.BadRequest("Honor tidak boleh kosong", nil)
		}
		honor := body.Honor.V
		if honor.IsNegative() {
			return UbahTutor{}, httpx.BadRequest("Honor tidak boleh negatif", nil)
		}
		if !honor.Equal(honor.Round(2)) {
			return UbahTutor{}, httpx.BadRequest("Honor maksimal 2 angka di belakang koma", nil)
		}
		if honor.GreaterThanOrEqual(batasNominal) {
			return UbahTutor{}, httpx.BadRequest("Honor melebihi batas maksimal", nil)
		}
		u.SetHonor = true
		u.Honor = honor
	}

	if body.HonorTambahan.Set {
		if body.HonorTambahan.Null {
			return UbahTutor{}, httpx.BadRequest("Honor tambahan tidak boleh kosong", nil)
		}
		tambahan := body.HonorTambahan.V
		if !tambahan.Equal(tambahan.Round(2)) {
			return UbahTutor{}, httpx.BadRequest("Honor tambahan maksimal 2 angka di belakang koma", nil)
		}
		if tambahan.Abs().GreaterThanOrEqual(batasNominal) {
			return UbahTutor{}, httpx.BadRequest("Honor tambahan melebihi batas maksimal", nil)
		}
		u.SetHonorTambahan = true
		u.HonorTambahan = tambahan
	}

	return u, nil
}
