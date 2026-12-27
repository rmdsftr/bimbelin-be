package pertemuan

import (
	"fmt"
	"strings"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
)

func validasiSiswa(input []SiswaInput) ([]uuid.UUID, error) {
	if len(input) == 0 {
		return nil, httpx.BadRequest("Siswa wajib dipilih", nil)
	}
	if len(input) > maksSiswa {
		return nil, httpx.BadRequest(fmt.Sprintf("Maksimal %d siswa per pertemuan", maksSiswa), nil)
	}

	ids := make([]uuid.UUID, 0, len(input))
	seen := make(map[uuid.UUID]struct{}, len(input))
	for i, s := range input {
		id, err := uuid.Parse(strings.TrimSpace(s.SiswaID))
		if err != nil {
			return nil, httpx.BadRequest(fmt.Sprintf("Id siswa ke-%d tidak valid", i+1), err)
		}
		if _, ok := seen[id]; ok {
			return nil, httpx.BadRequest(fmt.Sprintf("Siswa dengan id %s dikirim lebih dari sekali", id), nil)
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, nil
}

func validasiUbahSiswa(id, siswaID uuid.UUID, body UbahSiswaRequest) (UbahSiswa, error) {
	if !body.BiayaTambahan.Set && !body.Catatan.Set {
		return UbahSiswa{}, httpx.BadRequest("Tidak ada data yang diubah", nil)
	}

	u := UbahSiswa{PertemuanID: id, SiswaID: siswaID}

	if body.BiayaTambahan.Set {
		if body.BiayaTambahan.Null {
			return UbahSiswa{}, httpx.BadRequest("Biaya tambahan tidak boleh kosong", nil)
		}
		biaya := body.BiayaTambahan.V
		if !biaya.Equal(biaya.Round(2)) {
			return UbahSiswa{}, httpx.BadRequest("Biaya tambahan maksimal 2 angka di belakang koma", nil)
		}
		if biaya.Abs().GreaterThanOrEqual(batasNominal) {
			return UbahSiswa{}, httpx.BadRequest("Biaya tambahan melebihi batas maksimal", nil)
		}
		u.SetBiayaTambahan = true
		u.BiayaTambahan = biaya
	}

	if body.Catatan.Set {
		u.SetCatatan = true
		if !body.Catatan.Null {
			u.Catatan = opsional(body.Catatan.V)
		}
	}

	return u, nil
}
