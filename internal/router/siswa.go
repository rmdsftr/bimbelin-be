package router

import (
	"net/http"

	"bimbelin/internal/modules/siswa"
)

func siswaRoutes(mux *http.ServeMux, g guards, h *siswa.Handler) {
	mux.Handle("POST /siswa", g.owner(h.CreateSiswa))
	mux.Handle("GET /siswa", g.login(h.ListSiswa))
	mux.Handle("POST /siswa/tarif", g.owner(h.CreateTarif))
	mux.Handle("GET /siswa/tarif/{siswa_id}", g.owner(h.ListTarif))
	mux.Handle("PATCH /siswa/tarif/{id}", g.owner(h.UpdateTarif))
	mux.Handle("DELETE /siswa/tarif/{id}", g.owner(h.DeleteTarif))
	mux.Handle("GET /siswa/sekolah", g.owner(h.ListSekolah))
	mux.Handle("GET /siswa/ringkasan", g.login(h.RingkasanSiswa))
	mux.Handle("GET /siswa/{id}", g.login(h.DetailSiswa))
}
