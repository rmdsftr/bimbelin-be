package pertemuan

import (
	"fmt"

	"bimbelin/internal/platform/httpx"
)

const maksMateri = 20

func validasiMateriIDs(ids []int64) error {
	if ids == nil {
		return httpx.BadRequest("materi_ids wajib dikirim", nil)
	}
	if len(ids) > maksMateri {
		return httpx.BadRequest(fmt.Sprintf("Maksimal %d materi per pertemuan", maksMateri), nil)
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
