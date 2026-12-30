package health

import (
	"context"
	"net/http"

	"bimbelin/internal/platform/httpx"
)

type service interface {
	Cek(ctx context.Context) error
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h *Handler) Cek(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Cek(r.Context()); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Layanan berjalan normal", nil)
}
