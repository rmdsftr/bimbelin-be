package siswa

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"bimbelin/internal/helpers/pagination"
	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
)

type service interface {
	CreateSiswa(ctx context.Context, aktorID uuid.UUID, body CreateSiswaRequest) (Siswa, error)
	ListSekolah(ctx context.Context, search string) ([]string, error)
	GetListSiswa(ctx context.Context, p ListSiswaParams) ([]SiswaListItem, int64, error)
	GetSiswa(ctx context.Context, id uuid.UUID) (Siswa, error)
	UpdateSiswa(ctx context.Context, aktorID, id uuid.UUID, body UpdateSiswaRequest) (Siswa, error)
	UbahStatusSiswa(ctx context.Context, aktorID, id uuid.UUID, body UbahStatusSiswaRequest) (Siswa, error)
	DeleteSiswa(ctx context.Context, aktorID, id uuid.UUID) error
	GetRingkasan(ctx context.Context) (RingkasanSiswa, error)
	CreateTarif(ctx context.Context, aktorID uuid.UUID, body CreateTarifRequest) (TarifSiswa, error)
	ListTarif(ctx context.Context, siswaID uuid.UUID) ([]TarifSiswaItem, error)
	UpdateTarif(ctx context.Context, aktorID, id uuid.UUID, body UpdateTarifRequest) (TarifSiswa, error)
	DeleteTarif(ctx context.Context, aktorID, id uuid.UUID) error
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
	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body CreateSiswaRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	s, err := h.svc.CreateSiswa(r.Context(), actor.UserID, body)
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

func (h *Handler) UpdateSiswa(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path id tidak valid", err))
		return
	}

	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body UpdateSiswaRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	s, err := h.svc.UpdateSiswa(r.Context(), actor.UserID, id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Data siswa berhasil diubah", s)
}

func (h *Handler) UbahStatusSiswa(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path id tidak valid", err))
		return
	}

	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body UbahStatusSiswaRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	s, err := h.svc.UbahStatusSiswa(r.Context(), actor.UserID, id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	pesan := "Siswa berhasil dinonaktifkan"
	if s.IsActive {
		pesan = "Siswa berhasil diaktifkan"
	}
	httpx.WriteResponse(w, http.StatusOK, pesan, s)
}

func (h *Handler) DeleteSiswa(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path id tidak valid", err))
		return
	}

	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.DeleteSiswa(r.Context(), actor.UserID, id); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Siswa berhasil dihapus", nil)
}

func (h *Handler) RingkasanSiswa(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.GetRingkasan(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Ringkasan siswa berhasil diambil", data)
}

func (h *Handler) CreateTarif(w http.ResponseWriter, r *http.Request) {
	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body CreateTarifRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	t, err := h.svc.CreateTarif(r.Context(), actor.UserID, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Tarif siswa berhasil ditambahkan", t)
}

func (h *Handler) ListTarif(w http.ResponseWriter, r *http.Request) {
	siswaID, err := uuid.Parse(r.PathValue("siswa_id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path siswa_id tidak valid", err))
		return
	}

	list, err := h.svc.ListTarif(r.Context(), siswaID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List tarif siswa berhasil diambil", list)
}

func (h *Handler) UpdateTarif(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path id tidak valid", err))
		return
	}

	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body UpdateTarifRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	t, err := h.svc.UpdateTarif(r.Context(), actor.UserID, id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Tarif siswa berhasil diubah", t)
}

func (h *Handler) DeleteTarif(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path id tidak valid", err))
		return
	}

	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.DeleteTarif(r.Context(), actor.UserID, id); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Tarif siswa berhasil dihapus", nil)
}
