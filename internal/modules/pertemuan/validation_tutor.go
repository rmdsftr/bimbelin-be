package pertemuan

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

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

		if t.Honor != nil {
			if err := validasiHonor(fmt.Sprintf("Honor tutor ke-%d", i+1), *t.Honor); err != nil {
				return nil, err
			}
		}

		tutor = append(tutor, NewTutor{TutorID: id, Honor: t.Honor})
	}
	return tutor, nil
}

func validasiHonor(nama string, honor decimal.Decimal) error {
	if honor.IsNegative() {
		return httpx.BadRequest(nama+" tidak boleh negatif", nil)
	}
	if !honor.Equal(honor.Round(2)) {
		return httpx.BadRequest(nama+" maksimal 2 angka di belakang koma", nil)
	}
	if honor.GreaterThanOrEqual(batasNominal) {
		return httpx.BadRequest(nama+" melebihi batas maksimal", nil)
	}
	return nil
}

func validasiUbahTutor(id, tutorID uuid.UUID, body UbahTutorRequest) (UbahTutor, error) {
	if !body.Honor.Set && !body.HonorTambahan.Set {
		return UbahTutor{}, httpx.BadRequest("Tidak ada data yang diubah", nil)
	}

	u := UbahTutor{PertemuanID: id, TutorID: tutorID}

	if body.Honor.Set {
		if !body.Honor.Null {
			if err := validasiHonor("Honor", body.Honor.V); err != nil {
				return UbahTutor{}, err
			}
			u.Honor = &body.Honor.V
		}
		u.SetHonor = true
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
