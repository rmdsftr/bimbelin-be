package pertemuan

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/identity"
	"bimbelin/internal/platform/middleware/auth"
)

type tutorService interface {
	TambahTutorPertemuan(ctx context.Context, a identity.Actor, id uuid.UUID, baru []NewTutor) (DataDetail, error)
	UbahTutorPertemuan(ctx context.Context, a identity.Actor, u UbahTutor) (DataDetail, error)
	HapusTutorPertemuan(ctx context.Context, a identity.Actor, id, tutorID uuid.UUID) (DataDetail, error)
}

func (h *Handler) TambahTutorPertemuan(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body TambahTutorRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	tutor, err := validasiTutor(body.Tutor)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.TambahTutorPertemuan(r.Context(), actor, id, tutor)
	if err != nil {
		httpx.WriteError(w, r, errorTambahTutor(err))
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Tutor berhasil ditambahkan ke pertemuan", susunDetail(detail))
}

func (h *Handler) UbahTutorPertemuan(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	tutorID, err := httpx.PathUUID(r, "tutor_id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body UbahTutorRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	ubah, err := validasiUbahTutor(id, tutorID, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.UbahTutorPertemuan(r.Context(), actor, ubah)
	if err != nil {
		httpx.WriteError(w, r, errorUbahTutor(err))
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Honor tutor berhasil diubah", susunDetail(detail))
}

func (h *Handler) HapusTutorPertemuan(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	tutorID, err := httpx.PathUUID(r, "tutor_id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.HapusTutorPertemuan(r.Context(), actor, id, tutorID)
	if err != nil {
		httpx.WriteError(w, r, errorHapusTutor(err))
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Tutor berhasil dihapus dari pertemuan", susunDetail(detail))
}
