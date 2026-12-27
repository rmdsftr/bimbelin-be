package master

import (
	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
	"bimbelin/internal/platform/pagination"
	"context"
	"net/http"
)

type service interface {
	CreateJenjang(ctx context.Context, j CreateJenjang) error
	GetListJenjang(ctx context.Context, p pagination.Params) ([]Jenjang, int64, error)
	UpdateUrutanJenjang(ctx context.Context, j UpdateUrutan) error
	UpdateJenjang(ctx context.Context, id int64, j UpdateJenjang) error
	DeleteJenjang(ctx context.Context, id int64) error
	CreateMapel(ctx context.Context, m CreateMapel) error
	GetListMapel(ctx context.Context, status string, paging pagination.Params) ([]Mapel, int64, error)
	UpdateMapel(ctx context.Context, id int64, m UpdateMapel) error
	DeleteMapel(ctx context.Context, id int64) (bool, error)
	AktifkanMapel(ctx context.Context, id int64) error
	CreateMateri(ctx context.Context, a auth.Actor, m CreateMateri) error
	GetListMateri(ctx context.Context, a auth.Actor, p ListMateriParams) ([]Materi, int64, error)
	UpdateMateri(ctx context.Context, a auth.Actor, id int64, m UpdateMateri) error
	DeleteMateri(ctx context.Context, a auth.Actor, id int64) error
	UpdateUrutanMateri(ctx context.Context, a auth.Actor, u UpdateUrutanMateri) error
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h *Handler) CreateJenjang(w http.ResponseWriter, r *http.Request) {
	var req CreateJenjang
	if err := httpx.BindBody(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.CreateJenjang(r.Context(), req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Jenjang berhasil ditambahkan", nil)
}

func (h *Handler) ListJenjang(w http.ResponseWriter, r *http.Request) {
	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	items, total, err := h.svc.GetListJenjang(r.Context(), paging)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List jenjang berhasil diambil", pagination.NewPage(items, total, paging))
}

func (h *Handler) UpdateUrutanJenjang(w http.ResponseWriter, r *http.Request) {
	var req UpdateUrutan
	if err := httpx.BindBody(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.UpdateUrutanJenjang(r.Context(), req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Berhasil memperbarui urutan jenjang", nil)
}

func (h *Handler) UpdateJenjang(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var req UpdateJenjang
	if err := httpx.BindBody(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.UpdateJenjang(r.Context(), id, req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Jenjang berhasil diperbarui", nil)
}

func (h *Handler) DeleteJenjang(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.DeleteJenjang(r.Context(), id); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Jenjang berhasil dihapus", nil)
}

func (h *Handler) CreateMapel(w http.ResponseWriter, r *http.Request) {
	var req CreateMapel
	if err := httpx.BindBody(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.CreateMapel(r.Context(), req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Mata pelajaran berhasil ditambahkan", nil)
}

func (h *Handler) ListMapel(w http.ResponseWriter, r *http.Request) {
	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	items, total, err := h.svc.GetListMapel(r.Context(), r.URL.Query().Get("status"), paging)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List mapel berhasil diambil", pagination.NewPage(items, total, paging))
}

func (h *Handler) UpdateMapel(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var req UpdateMapel
	if err := httpx.BindBody(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.UpdateMapel(r.Context(), id, req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Mata pelajaran berhasil diperbarui", nil)
}

func (h *Handler) DeleteMapel(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	softDelete, err := h.svc.DeleteMapel(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	msg := "Mata pelajaran berhasil dihapus"
	if softDelete {
		msg = "Mata pelajaran dinonaktifkan karena masih digunakan"
	}
	httpx.WriteResponse(w, http.StatusOK, msg, HapusMapel{SoftDelete: softDelete})
}

func (h *Handler) CreateMateri(w http.ResponseWriter, r *http.Request) {
	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var req CreateMateri
	if err := httpx.BindBody(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.CreateMateri(r.Context(), actor, req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Materi berhasil ditambahkan", nil)
}

func (h *Handler) ListMateri(w http.ResponseWriter, r *http.Request) {
	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	q := r.URL.Query()
	items, total, err := h.svc.GetListMateri(r.Context(), actor, ListMateriParams{
		Jenjang: q.Get("jenjang"),
		Mapel:   q.Get("mapel"),
		Search:  q.Get("search"),
		Status:  q.Get("status"),
		Paging:  paging,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List materi berhasil diambil", pagination.NewPage(items, total, paging))
}

func (h *Handler) AktifkanMapel(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.AktifkanMapel(r.Context(), id); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Mata pelajaran berhasil diaktifkan kembali", nil)
}

func (h *Handler) UpdateMateri(w http.ResponseWriter, r *http.Request) {
	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	id, err := httpx.PathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var req UpdateMateri
	if err := httpx.BindBody(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.UpdateMateri(r.Context(), actor, id, req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Materi berhasil diperbarui", nil)
}

func (h *Handler) DeleteMateri(w http.ResponseWriter, r *http.Request) {
	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	id, err := httpx.PathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.DeleteMateri(r.Context(), actor, id); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Materi berhasil dihapus", nil)
}

func (h *Handler) UpdateUrutanMateri(w http.ResponseWriter, r *http.Request) {
	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var req UpdateUrutanMateri
	if err := httpx.BindBody(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.UpdateUrutanMateri(r.Context(), actor, req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Berhasil memperbarui urutan materi", nil)
}
