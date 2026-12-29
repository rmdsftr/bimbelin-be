package pertemuan

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/identity"
	"bimbelin/internal/platform/middleware/auth"
)

type materiService interface {
	SimpanMateriPertemuan(ctx context.Context, a identity.Actor, id uuid.UUID, materiIDs []int64, baru *MateriBaru) ([]DataMateri, error)
}

func (h *Handler) SimpanMateriPertemuan(w http.ResponseWriter, r *http.Request) {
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

	var body SimpanMateriRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	baru, err := validasiSimpanMateri(body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	materi, err := h.svc.SimpanMateriPertemuan(r.Context(), actor, id, body.MateriIDs, baru)
	if err != nil {
		httpx.WriteError(w, r, errorSimpanMateri(err))
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Materi pertemuan berhasil disimpan", susunMateri(materi))
}
