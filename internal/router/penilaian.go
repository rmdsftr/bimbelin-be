package router

import (
	"net/http"

	"bimbelin/internal/modules/penilaian"
)

func penilaianRoutes(mux *http.ServeMux, g guards, h *penilaian.Handler) {
	mux.Handle("POST /penilaian/komponen", g.login(h.CreatePenilaian))
	mux.Handle("GET /penilaian/pertemuan/{pertemuan_id}", g.login(h.ListPenilaianPertemuan))
	mux.Handle("PUT /penilaian/komponen/{penilaian_id}", g.login(h.UbahKomponenPenilaian))
	mux.Handle("PUT /penilaian/siswa/{penilaian_id}", g.login(h.SimpanPenilaianSiswa))
	mux.Handle("GET /penilaian/siswa/{siswa_id}", g.owner(h.ListPenilaianSiswa))
	mux.Handle("PUT /penilaian/kehadiran/{pertemuan_id}", g.login(h.SimpanKehadiran))
}
