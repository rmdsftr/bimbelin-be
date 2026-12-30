package aktivitas

import (
	"context"
	"net/http"

	"bimbelin/internal/helpers/pagination"
	"bimbelin/internal/platform/httpx"
)

type service interface {
	GetListLog(ctx context.Context, p ListLogParams) ([]LogAktivitas, int64, error)
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h *Handler) ListLog(w http.ResponseWriter, r *http.Request) {
	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	q := r.URL.Query()
	items, total, err := h.svc.GetListLog(r.Context(), ListLogParams{
		TanggalDari:   q.Get("tanggal_dari"),
		TanggalSampai: q.Get("tanggal_sampai"),
		Search:        q.Get("search"),
		Paging:        paging,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List log aktivitas berhasil diambil", pagination.NewPage(items, total, paging))
}
