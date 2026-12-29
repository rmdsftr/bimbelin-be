package router

import (
	"net/http"

	"bimbelin/internal/modules/pertemuan"
)

func pertemuanRoutes(mux *http.ServeMux, g guards, h *pertemuan.Handler) {
	mux.Handle("POST /pertemuan", g.login(h.CreatePertemuan))
	mux.Handle("GET /pertemuan", g.owner(h.ListPertemuan))
	mux.Handle("GET /pertemuan/{id}", g.login(h.DetailPertemuan))
	mux.Handle("PATCH /pertemuan/{id}", g.login(h.UbahPertemuan))
	mux.Handle("DELETE /pertemuan/{id}", g.login(h.HapusPertemuan))
	mux.Handle("PUT /pertemuan/{id}/materi", g.login(h.SimpanMateriPertemuan))
	mux.Handle("POST /pertemuan/{id}/siswa", g.login(h.TambahSiswaPertemuan))
	mux.Handle("PATCH /pertemuan/{id}/siswa/{siswa_id}", g.owner(h.UbahSiswaPertemuan))
	mux.Handle("DELETE /pertemuan/{id}/siswa/{siswa_id}", g.login(h.HapusSiswaPertemuan))
	mux.Handle("POST /pertemuan/{id}/tutor", g.owner(h.TambahTutorPertemuan))
	mux.Handle("PATCH /pertemuan/{id}/tutor/{tutor_id}", g.owner(h.UbahTutorPertemuan))
	mux.Handle("DELETE /pertemuan/{id}/tutor/{tutor_id}", g.owner(h.HapusTutorPertemuan))
	mux.Handle("PATCH /pertemuan/{id}/status", g.login(h.UbahStatusPertemuan))
	mux.Handle("POST /pertemuan/{id}/dokumentasi", g.login(h.UploadDokumentasi))
	mux.Handle("DELETE /pertemuan/{id}/dokumentasi/{dokumentasi_id}", g.login(h.HapusDokumentasi))
}
