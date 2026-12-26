package router

import (
	"net/http"

	"bimbelin/internal/modules/honor"
)

func honorRoutes(mux *http.ServeMux, g guards, h *honor.Handler) {
	mux.Handle("GET /honor", g.owner(h.ListHonor))
	mux.Handle("GET /honor/calon", g.owner(h.ListCalon))
	mux.Handle("GET /honor/tutor/{tutor_id}", g.login(h.ListHonorTutor))
	mux.Handle("POST /honor/pembayaran", g.owner(h.CatatPembayaran))
	mux.Handle("GET /honor/{id}", g.login(h.DetailHonor))
	mux.Handle("PATCH /honor/{id}", g.owner(h.UbahHonor))
	mux.Handle("PATCH /honor/{id}/status", g.owner(h.UbahStatusHonor))
	mux.Handle("POST /honor/{id}/item", g.owner(h.TambahItemHonor))
	mux.Handle("DELETE /honor/{id}/item/{honor_item_id}", g.owner(h.HapusItemHonor))
	mux.Handle("DELETE /honor/{id}", g.owner(h.HapusHonor))
	mux.Handle("POST /honor", g.owner(h.CreateHonor))
}
