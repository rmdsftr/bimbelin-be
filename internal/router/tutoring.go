package router

import (
	"net/http"

	"bimbelin/internal/modules/tutoring"
)

func tutoringRoutes(mux *http.ServeMux, g guards, h *tutoring.Handler) {
	mux.Handle("POST /tutoring/tutor-mapel", g.owner(h.TambahTutorMapel))
	mux.Handle("GET /tutoring/tutor-mapel", g.owner(h.ListTutorMapel))
	mux.Handle("GET /tutoring/tutor-mapel/{tutor_id}", g.login(h.ListMapelTutor))
	mux.Handle("DELETE /tutoring/tutor-mapel/{mapel_id}/{tutor_id}", g.owner(h.HapusTutorMapel))
	mux.Handle("GET /tutoring/pertemuan/{tutor_id}", g.login(h.ListPertemuanTutor))
	mux.Handle("GET /tutoring/siswa-mapel/{tutor_id}", g.login(h.ListSiswaTutor))
	mux.Handle("GET /tutoring/calon-siswa/{mapel_id}", g.login(h.ListCalonSiswa))
}
