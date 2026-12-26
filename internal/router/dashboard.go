package router

import (
	"net/http"

	"bimbelin/internal/modules/dashboard"
)

func dashboardRoutes(mux *http.ServeMux, g guards, h *dashboard.Handler) {
	mux.Handle("GET /dashboard/ringkasan", g.owner(h.Ringkasan))
	mux.Handle("GET /dashboard/jadwal", g.owner(h.Jadwal))
	mux.Handle("GET /dashboard/tindak-lanjut", g.owner(h.TindakLanjut))
	mux.Handle("GET /dashboard/keuangan", g.owner(h.Keuangan))
	mux.Handle("GET /dashboard/grafik", g.owner(h.Grafik))
	mux.Handle("GET /dashboard/tutor/ringkasan", g.login(h.RingkasanTutor))
	mux.Handle("GET /dashboard/tutor/jadwal", g.login(h.JadwalTutor))
	mux.Handle("GET /dashboard/tutor/tindak-lanjut", g.login(h.TindakLanjutTutor))
	mux.Handle("GET /dashboard/tutor/honor", g.login(h.HonorTutor))
}
