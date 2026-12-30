package router

import (
	"net/http"

	"bimbelin/internal/modules/aktivitas"
)

func aktivitasRoutes(mux *http.ServeMux, g guards, h *aktivitas.Handler) {
	mux.Handle("GET /log-aktivitas", g.owner(h.ListLog))
}
