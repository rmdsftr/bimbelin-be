package router

import (
	"net/http"

	"bimbelin/internal/modules/laporan"
)

func laporanRoutes(mux *http.ServeMux, g guards, l limits, h *laporan.Handler) {
	mux.Handle("POST /laporan/siswa/narasi", g.owner(l.narasi(h.GenerateNarasi)))
	mux.Handle("POST /laporan/siswa", g.owner(h.CreateLaporan))
	mux.Handle("GET /laporan/siswa/{siswa_id}", g.owner(h.ListLaporanSiswa))
	mux.Handle("GET /laporan/pdf/{laporan_id}", g.owner(h.DownloadPDF))
	mux.Handle("PATCH /laporan/{laporan_id}", g.owner(h.UbahLaporan))
	mux.Handle("PATCH /laporan/{laporan_id}/status", g.owner(h.UbahStatusLaporan))
	mux.Handle("DELETE /laporan/{laporan_id}", g.owner(h.HapusLaporan))
}
