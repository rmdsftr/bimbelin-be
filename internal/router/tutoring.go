package router

import (
	"net/http"

	"bimbelin/internal/modules/tutoring"
)

func tutoringRoutes(mux *http.ServeMux, g guards, h *tutoring.Handler) {
	mux.Handle("POST /tutoring/tutor-mapel", g.owner(h.TambahTutorMapel))
	mux.Handle("GET /tutoring/tutor-mapel", g.owner(h.ListTutorMapel))
	mux.Handle("DELETE /tutoring/tutor-mapel/{mapel_id}/{tutor_id}", g.owner(h.HapusTutorMapel))
}
