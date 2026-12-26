package router

import (
	"net/http"

	"bimbelin/internal/modules/tagihan"
)

func tagihanRoutes(mux *http.ServeMux, g guards, h *tagihan.Handler) {
	mux.Handle("GET /tagihan", g.owner(h.ListTagihan))
	mux.Handle("GET /tagihan/calon", g.owner(h.ListCalon))
	mux.Handle("GET /tagihan/siswa/{siswa_id}", g.owner(h.ListTagihanSiswa))
	mux.Handle("POST /tagihan/pembayaran", g.owner(h.CatatPembayaran))
	mux.Handle("GET /tagihan/{id}", g.owner(h.DetailTagihan))
	mux.Handle("PATCH /tagihan/{id}", g.owner(h.UbahTagihan))
	mux.Handle("PATCH /tagihan/{id}/status", g.owner(h.UbahStatusTagihan))
	mux.Handle("POST /tagihan/{id}/item", g.owner(h.TambahItemTagihan))
	mux.Handle("DELETE /tagihan/{id}/item/{tagihan_item_id}", g.owner(h.HapusItemTagihan))
	mux.Handle("DELETE /tagihan/{id}", g.owner(h.HapusTagihan))
	mux.Handle("POST /tagihan", g.owner(h.CreateTagihan))
}
