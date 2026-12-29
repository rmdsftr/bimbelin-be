package pertemuan

import (
	"fmt"
	"strings"

	"bimbelin/internal/helpers/topik"
	"bimbelin/internal/platform/httpx"
)

const maksMateri = 20

func validasiSimpanMateri(body SimpanMateriRequest) (*MateriBaru, error) {
	if err := validasiMateriIDs(body.MateriIDs); err != nil {
		return nil, err
	}

	jumlah := len(body.MateriIDs)
	if body.MateriBaru != nil {
		jumlah++
	}
	if jumlah > maksMateri {
		return nil, httpx.BadRequest(fmt.Sprintf("Maksimal %d materi per pertemuan", maksMateri), nil)
	}

	if body.MateriBaru == nil {
		return nil, nil
	}
	return validasiMateriBaru(*body.MateriBaru)
}

func validasiMateriBaru(m MateriBaruInput) (*MateriBaru, error) {
	if m.JenjangID < 1 {
		return nil, httpx.BadRequest("Jenjang materi baru wajib dipilih", nil)
	}
	topikMateri, err := topik.Validate(m.Topik)
	if err != nil {
		return nil, err
	}

	baru := &MateriBaru{JenjangID: m.JenjangID, Topik: topikMateri}
	if m.Deskripsi != nil {
		if deskripsi := strings.TrimSpace(*m.Deskripsi); deskripsi != "" {
			baru.Deskripsi = &deskripsi
		}
	}
	return baru, nil
}

func validasiMateriIDs(ids []int64) error {
	if ids == nil {
		return httpx.BadRequest("materi_ids wajib dikirim", nil)
	}

	seen := make(map[int64]struct{}, len(ids))
	for i, id := range ids {
		if id < 1 {
			return httpx.BadRequest(fmt.Sprintf("Id materi ke-%d tidak valid", i+1), nil)
		}
		if _, ok := seen[id]; ok {
			return httpx.BadRequest(fmt.Sprintf("Materi dengan id %d dikirim lebih dari sekali", id), nil)
		}
		seen[id] = struct{}{}
	}
	return nil
}
