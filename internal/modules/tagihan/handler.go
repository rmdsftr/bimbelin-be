package tagihan

import (
	"context"
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
	"bimbelin/internal/platform/pagination"
)

type service interface {
	ListCalonTagihan(ctx context.Context, p ListCalonParams) ([]CalonTagihanSiswa, int64, error)
	CreateTagihan(ctx context.Context, createdBy uuid.UUID, body CreateTagihanRequest) (DetailTagihan, error)
	GetListTagihan(ctx context.Context, p ListTagihanParams) ([]TagihanListItem, int64, error)
	GetDetailTagihan(ctx context.Context, id uuid.UUID) (DetailTagihan, error)
	UbahStatusTagihan(ctx context.Context, id uuid.UUID, body UbahStatusTagihanRequest) (DetailTagihan, error)
	UbahTagihan(ctx context.Context, id uuid.UUID, body UbahTagihanRequest) (DetailTagihan, error)
	TambahItemTagihan(ctx context.Context, id uuid.UUID, body TambahItemRequest) (DetailTagihan, error)
	HapusItemTagihan(ctx context.Context, id, itemID uuid.UUID) (DetailTagihan, error)
	HapusTagihan(ctx context.Context, id uuid.UUID) error
	CatatPembayaran(ctx context.Context, createdBy uuid.UUID, body CatatPembayaranRequest) (DetailTagihan, error)
	GetListTagihanSiswa(ctx context.Context, siswaID uuid.UUID, p ListTagihanParams) ([]TagihanListItem, int64, error)
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h *Handler) ListCalon(w http.ResponseWriter, r *http.Request) {
	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	items, total, err := h.svc.ListCalonTagihan(r.Context(), ListCalonParams{
		Search: r.URL.Query().Get("search"),
		Paging: paging,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List calon tagihan berhasil diambil", pagination.NewPage(items, total, paging))
}

func (h *Handler) CreateTagihan(w http.ResponseWriter, r *http.Request) {
	userID, err := userIDDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body CreateTagihanRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.CreateTagihan(r.Context(), userID, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Tagihan berhasil dibuat", detail)
}

func (h *Handler) ListTagihan(w http.ResponseWriter, r *http.Request) {
	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	items, total, err := h.svc.GetListTagihan(r.Context(), paramsListTagihan(r, paging))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List tagihan berhasil diambil", pagination.NewPage(items, total, paging))
}

func (h *Handler) ListTagihanSiswa(w http.ResponseWriter, r *http.Request) {
	siswaID, err := pathUUID(r, "siswa_id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	items, total, err := h.svc.GetListTagihanSiswa(r.Context(), siswaID, paramsListTagihan(r, paging))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List tagihan siswa berhasil diambil", pagination.NewPage(items, total, paging))
}

func paramsListTagihan(r *http.Request, paging pagination.Params) ListTagihanParams {
	q := r.URL.Query()
	return ListTagihanParams{
		TanggalDari:      q.Get("tanggal_dari"),
		TanggalSampai:    q.Get("tanggal_sampai"),
		Status:           q["status"],
		StatusPembayaran: q["status_pembayaran"],
		Search:           q.Get("search"),
		Urutan:           q.Get("urutan"),
		Paging:           paging,
	}
}

func (h *Handler) DetailTagihan(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.GetDetailTagihan(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Detail tagihan berhasil diambil", detail)
}

func (h *Handler) UbahStatusTagihan(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body UbahStatusTagihanRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.UbahStatusTagihan(r.Context(), id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Tagihan berhasil difinalkan", detail)
}

func (h *Handler) UbahTagihan(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body UbahTagihanRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.UbahTagihan(r.Context(), id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Tagihan berhasil diubah", detail)
}

func (h *Handler) TambahItemTagihan(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body TambahItemRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.TambahItemTagihan(r.Context(), id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Pertemuan berhasil ditambahkan ke tagihan", detail)
}

func (h *Handler) HapusItemTagihan(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	itemID, err := pathUUID(r, "tagihan_item_id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.HapusItemTagihan(r.Context(), id, itemID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Pertemuan berhasil dikeluarkan dari tagihan", detail)
}

func (h *Handler) HapusTagihan(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.HapusTagihan(r.Context(), id); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Tagihan berhasil dihapus", nil)
}

func pathUUID(r *http.Request, nama string) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue(nama))
	if err != nil {
		return uuid.Nil, httpx.BadRequest(fmt.Sprintf("Path %s tidak valid", nama), err)
	}
	return id, nil
}

func (h *Handler) CatatPembayaran(w http.ResponseWriter, r *http.Request) {
	userID, err := userIDDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body CatatPembayaranRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.CatatPembayaran(r.Context(), userID, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Pembayaran berhasil dicatat", detail)
}

func userIDDari(r *http.Request) (uuid.UUID, error) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		return uuid.Nil, httpx.Unauthorized("Kamu belum login", nil)
	}
	userID, err := uuid.Parse(p.UserID)
	if err != nil {
		return uuid.Nil, httpx.Unauthorized("Token tidak valid", err)
	}
	return userID, nil
}
