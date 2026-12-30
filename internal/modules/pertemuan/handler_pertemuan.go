package pertemuan

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"bimbelin/internal/helpers/pagination"
	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/identity"
	"bimbelin/internal/platform/middleware/auth"
)

type pertemuanService interface {
	CreatePertemuan(ctx context.Context, a identity.Actor, n NewPertemuan) (PertemuanDibuat, error)
	GetListPertemuan(ctx context.Context, f PertemuanFilter) ([]RingkasanPertemuan, int64, error)
	GetDetailPertemuan(ctx context.Context, a identity.Actor, id uuid.UUID) (DataDetail, error)
	UbahPertemuan(ctx context.Context, a identity.Actor, u UbahPertemuan) (DataDetail, error)
	UbahStatusPertemuan(ctx context.Context, a identity.Actor, id uuid.UUID, status string) (DataDetail, error)
	HapusPertemuan(ctx context.Context, a identity.Actor, id uuid.UUID) error
}

func (h *Handler) CreatePertemuan(w http.ResponseWriter, r *http.Request) {
	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body CreatePertemuanRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	pertemuan, err := validasiPertemuanBaru(actor, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	created, err := h.svc.CreatePertemuan(r.Context(), actor, pertemuan)
	if err != nil {
		httpx.WriteError(w, r, errorCreatePertemuan(actor, err))
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Pertemuan berhasil dibuat", susunPertemuanSesuaiRole(actor, created))
}

func (h *Handler) ListPertemuan(w http.ResponseWriter, r *http.Request) {
	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	q := r.URL.Query()
	filter, err := buildFilter(ListPertemuanParams{
		TanggalDari:   q.Get("tanggal_dari"),
		TanggalSampai: q.Get("tanggal_sampai"),
		Status:        q["status"],
		MapelID:       q.Get("mapel_id"),
		Honor:         q.Get("honor"),
		Search:        q.Get("search"),
		Urutan:        q.Get("urutan"),
		Paging:        paging,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	items, total, err := h.svc.GetListPertemuan(r.Context(), filter)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List pertemuan berhasil diambil", pagination.NewPage(susunList(items), total, paging))
}

func (h *Handler) DetailPertemuan(w http.ResponseWriter, r *http.Request) {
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

	detail, err := h.svc.GetDetailPertemuan(r.Context(), actor, id)
	if err != nil {
		httpx.WriteError(w, r, errorPertemuan(err))
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Detail pertemuan berhasil diambil", susunDetailSesuaiRole(actor, detail))
}

func (h *Handler) UbahPertemuan(w http.ResponseWriter, r *http.Request) {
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

	var body UbahPertemuanRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	ubah, err := validasiUbahPertemuan(id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.UbahPertemuan(r.Context(), actor, ubah)
	if err != nil {
		httpx.WriteError(w, r, errorUbahPertemuan(err))
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Pertemuan berhasil diubah", susunDetailSesuaiRole(actor, detail))
}

func (h *Handler) UbahStatusPertemuan(w http.ResponseWriter, r *http.Request) {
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

	var body UbahStatusRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	status, err := validasiUbahStatus(body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.UbahStatusPertemuan(r.Context(), actor, id, status)
	if err != nil {
		httpx.WriteError(w, r, errorUbahStatus(err))
		return
	}

	pesan := "Pertemuan berhasil diselesaikan"
	if detail.Pertemuan.Status == statusBatal {
		pesan = "Pertemuan berhasil dibatalkan"
	}
	httpx.WriteResponse(w, http.StatusOK, pesan, susunDetailSesuaiRole(actor, detail))
}

func (h *Handler) HapusPertemuan(w http.ResponseWriter, r *http.Request) {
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

	if err := h.svc.HapusPertemuan(r.Context(), actor, id); err != nil {
		httpx.WriteError(w, r, errorHapusPertemuan(err))
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Pertemuan berhasil dihapus", nil)
}
