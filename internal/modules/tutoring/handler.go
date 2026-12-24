package tutoring

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/pagination"
)

type service interface {
	TambahTutorMapel(ctx context.Context, body TambahTutorMapelRequest) (HasilTambahTutor, error)
	GetListTutorMapel(ctx context.Context, p ListTutorMapelParams) ([]MapelTutor, int64, error)
	HapusTutorMapel(ctx context.Context, mapelID int64, userID uuid.UUID) error
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h *Handler) TambahTutorMapel(w http.ResponseWriter, r *http.Request) {
	var body TambahTutorMapelRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	hasil, err := h.svc.TambahTutorMapel(r.Context(), body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Pengajar berhasil ditambahkan ke mapel", hasil)
}

func (h *Handler) ListTutorMapel(w http.ResponseWriter, r *http.Request) {
	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	q := r.URL.Query()
	items, total, err := h.svc.GetListTutorMapel(r.Context(), ListTutorMapelParams{
		Search:  q.Get("search"),
		Status:  q.Get("status"),
		MapelID: q.Get("mapel_id"),
		Paging:  paging,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List pengajar mapel berhasil diambil", pagination.NewPage(items, total, paging))
}

func (h *Handler) HapusTutorMapel(w http.ResponseWriter, r *http.Request) {
	mapelID, err := httpx.PathInt64(r, "mapel_id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	tutorID, err := uuid.Parse(r.PathValue("tutor_id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path tutor_id tidak valid", err))
		return
	}

	if err := h.svc.HapusTutorMapel(r.Context(), mapelID, tutorID); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Pengajar berhasil dihapus dari mapel", nil)
}
