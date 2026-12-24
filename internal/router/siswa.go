package router

import (
	"net/http"

	"bimbelin/internal/modules/siswa"
)

func siswaRoutes(mux *http.ServeMux, g guards, h *siswa.Handler) {
	mux.Handle("POST /siswa", g.owner(h.CreateSiswa))
	mux.Handle("GET /siswa", g.login(h.ListSiswa))
	mux.Handle("GET /siswa/sekolah", g.owner(h.ListSekolah))
	mux.Handle("GET /siswa/ringkasan", g.login(h.RingkasanSiswa))
	mux.Handle("GET /siswa/{id}", g.login(h.DetailSiswa))
}
