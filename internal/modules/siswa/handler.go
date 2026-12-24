package siswa

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/pagination"
)

type service interface {
	CreateSiswa(ctx context.Context, body CreateSiswaRequest) (Siswa, error)
	ListSekolah(ctx context.Context, search string) ([]string, error)
	GetListSiswa(ctx context.Context, p ListSiswaParams) ([]SiswaListItem, int64, error)
	GetSiswa(ctx context.Context, id uuid.UUID) (Siswa, error)
	GetRingkasan(ctx context.Context) (RingkasanSiswa, error)
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h *Handler) CreateSiswa(w http.ResponseWriter, r *http.Request) {
	var body CreateSiswaRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	s, err := h.svc.CreateSiswa(r.Context(), body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Siswa berhasil didaftarkan", s)
}

func (h *Handler) ListSekolah(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListSekolah(r.Context(), r.URL.Query().Get("search"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List sekolah berhasil diambil", list)
}

func (h *Handler) ListSiswa(w http.ResponseWriter, r *http.Request) {
	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	q := r.URL.Query()
	items, total, err := h.svc.GetListSiswa(r.Context(), ListSiswaParams{
		Search:  q.Get("search"),
		Status:  q.Get("status"),
		Jenjang: q.Get("jenjang"),
		Paging:  paging,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List siswa berhasil diambil", pagination.NewPage(items, total, paging))
}

func (h *Handler) DetailSiswa(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path id tidak valid", err))
		return
	}

	s, err := h.svc.GetSiswa(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Detail siswa berhasil diambil", s)
}

func (h *Handler) RingkasanSiswa(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.GetRingkasan(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Ringkasan siswa berhasil diambil", data)
}
