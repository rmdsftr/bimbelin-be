package router

import (
	"bimbelin/internal/modules/master"
	"net/http"
)

func masterRoutes(mux *http.ServeMux, g guards, h *master.Handler) {
	mux.Handle("POST /master/jenjang", g.owner(h.CreateJenjang))
	mux.Handle("GET /master/jenjang", g.login(h.ListJenjang))
	mux.Handle("PUT /master/jenjang/urutan", g.owner(h.UpdateUrutanJenjang))
	mux.Handle("PATCH /master/jenjang/{id}", g.owner(h.UpdateJenjang))
	mux.Handle("DELETE /master/jenjang/{id}", g.owner(h.DeleteJenjang))

	mux.Handle("POST /master/mapel", g.owner(h.CreateMapel))
	mux.Handle("GET /master/mapel", g.login(h.ListMapel))
	mux.Handle("PATCH /master/mapel/{id}", g.owner(h.UpdateMapel))
	mux.Handle("DELETE /master/mapel/{id}", g.owner(h.DeleteMapel))
	mux.Handle("POST /master/mapel/{id}/aktifkan", g.owner(h.AktifkanMapel))

	mux.Handle("POST /master/materi", g.owner(h.CreateMateri))
	mux.Handle("GET /master/materi", g.login(h.ListMateri))
	mux.Handle("PUT /master/materi/urutan", g.owner(h.UpdateUrutanMateri))
	mux.Handle("PATCH /master/materi/{id}", g.owner(h.UpdateMateri))
	mux.Handle("PUT /master/materi/{id}/tujuan/urutan", g.owner(h.UpdateUrutanTujuanMateri))
	mux.Handle("DELETE /master/materi/{id}", g.owner(h.DeleteMateri))
}
