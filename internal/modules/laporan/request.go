package laporan

import "bimbelin/internal/helpers/optional"

type NarasiRequest struct {
	SiswaID           string   `json:"siswa_id"`
	PeriodeMulai      string   `json:"periode_mulai"`
	PeriodeSelesai    string   `json:"periode_selesai"`
	PertemuanSiswaIDs []string `json:"pertemuan_siswa_ids"`
}

type CreateLaporanRequest struct {
	NarasiRequest
	Narasi string `json:"narasi"`
}

type UbahLaporanRequest struct {
	Narasi         optional.Value[string] `json:"narasi"`
	PeriodeMulai   optional.Value[string] `json:"periode_mulai"`
	PeriodeSelesai optional.Value[string] `json:"periode_selesai"`
}
