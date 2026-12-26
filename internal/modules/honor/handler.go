package honor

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
	ListCalonHonor(ctx context.Context, p ListCalonParams) ([]CalonHonorTutor, int64, error)
	GetListHonor(ctx context.Context, p ListHonorParams) ([]HonorListItem, int64, error)
	CreateHonor(ctx context.Context, createdBy uuid.UUID, body CreateHonorRequest) (DetailHonor, error)
	GetDetailHonor(ctx context.Context, a Aktor, id uuid.UUID) (DetailHonor, error)
	UbahHonor(ctx context.Context, id uuid.UUID, body UbahHonorRequest) (DetailHonor, error)
	UbahStatusHonor(ctx context.Context, id uuid.UUID, body UbahStatusHonorRequest) (DetailHonor, error)
	TambahItemHonor(ctx context.Context, id uuid.UUID, body TambahItemRequest) (DetailHonor, error)
	HapusItemHonor(ctx context.Context, id, itemID uuid.UUID) (DetailHonor, error)
	HapusHonor(ctx context.Context, id uuid.UUID) error
	CatatPembayaran(ctx context.Context, createdBy uuid.UUID, body CatatPembayaranRequest) (DetailHonor, error)
	GetListHonorTutor(ctx context.Context, a Aktor, tutorID uuid.UUID, p ListHonorParams) ([]HonorListItem, int64, error)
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

	items, total, err := h.svc.ListCalonHonor(r.Context(), ListCalonParams{
		Search: r.URL.Query().Get("search"),
		Paging: paging,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List calon honor berhasil diambil", pagination.NewPage(items, total, paging))
}

func (h *Handler) ListHonor(w http.ResponseWriter, r *http.Request) {
	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	items, total, err := h.svc.GetListHonor(r.Context(), paramsListHonor(r, paging))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List honor berhasil diambil", pagination.NewPage(items, total, paging))
}

func (h *Handler) ListHonorTutor(w http.ResponseWriter, r *http.Request) {
	tutorID, err := pathUUID(r, "tutor_id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	a, err := aktorDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	items, total, err := h.svc.GetListHonorTutor(r.Context(), a, tutorID, paramsListHonor(r, paging))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List honor tutor berhasil diambil", pagination.NewPage(items, total, paging))
}

func paramsListHonor(r *http.Request, paging pagination.Params) ListHonorParams {
	q := r.URL.Query()
	return ListHonorParams{
		TanggalDari:      q.Get("tanggal_dari"),
		TanggalSampai:    q.Get("tanggal_sampai"),
		Status:           q["status"],
		StatusPembayaran: q["status_pembayaran"],
		Search:           q.Get("search"),
		Urutan:           q.Get("urutan"),
		Paging:           paging,
	}
}

func (h *Handler) CreateHonor(w http.ResponseWriter, r *http.Request) {
	userID, err := userIDDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body CreateHonorRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.CreateHonor(r.Context(), userID, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Honor berhasil dibuat", detail)
}

func (h *Handler) DetailHonor(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	a, err := aktorDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.GetDetailHonor(r.Context(), a, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Detail honor berhasil diambil", detail)
}

func (h *Handler) UbahHonor(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body UbahHonorRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.UbahHonor(r.Context(), id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Honor berhasil diubah", detail)
}

func (h *Handler) UbahStatusHonor(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body UbahStatusHonorRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.UbahStatusHonor(r.Context(), id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Honor berhasil difinalkan", detail)
}

func (h *Handler) TambahItemHonor(w http.ResponseWriter, r *http.Request) {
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

	detail, err := h.svc.TambahItemHonor(r.Context(), id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Pertemuan berhasil ditambahkan ke honor", detail)
}

func (h *Handler) HapusItemHonor(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	itemID, err := pathUUID(r, "honor_item_id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.HapusItemHonor(r.Context(), id, itemID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Pertemuan berhasil dikeluarkan dari honor", detail)
}

func (h *Handler) HapusHonor(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.HapusHonor(r.Context(), id); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Honor berhasil dihapus", nil)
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

func pathUUID(r *http.Request, nama string) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue(nama))
	if err != nil {
		return uuid.Nil, httpx.BadRequest(fmt.Sprintf("Path %s tidak valid", nama), err)
	}
	return id, nil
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

func aktorDari(r *http.Request) (Aktor, error) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		return Aktor{}, httpx.Unauthorized("Kamu belum login", nil)
	}
	userID, err := uuid.Parse(p.UserID)
	if err != nil {
		return Aktor{}, httpx.Unauthorized("Token tidak valid", err)
	}
	return Aktor{UserID: userID, IsOwner: p.Role == auth.RoleOwner}, nil
}
