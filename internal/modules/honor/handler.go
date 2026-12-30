package honor

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/helpers/pagination"
	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
)

const (
	batasWaktuUpload = 2 * time.Minute
	memoriMultipart  = 10 << 20
	maksRequestBukti = maksUkuranBukti + 1<<20
)

type service interface {
	ListCalonHonor(ctx context.Context, p ListCalonParams) ([]CalonHonorTutor, int64, error)
	GetListHonor(ctx context.Context, p ListHonorParams) ([]HonorListItem, int64, error)
	CreateHonor(ctx context.Context, createdBy uuid.UUID, body CreateHonorRequest) (DetailHonor, error)
	GetDetailHonor(ctx context.Context, a auth.Actor, id uuid.UUID) (DetailHonor, error)
	UbahHonor(ctx context.Context, id uuid.UUID, body UbahHonorRequest) (DetailHonor, error)
	UbahStatusHonor(ctx context.Context, userID, id uuid.UUID, body UbahStatusHonorRequest) (DetailHonor, error)
	TambahItemHonor(ctx context.Context, id uuid.UUID, body TambahItemRequest) (DetailHonor, error)
	HapusItemHonor(ctx context.Context, id, itemID uuid.UUID) (DetailHonor, error)
	HapusHonor(ctx context.Context, id uuid.UUID) error
	CatatPembayaran(ctx context.Context, createdBy uuid.UUID, body CatatPembayaranRequest) (DetailHonor, error)
	GetListHonorTutor(ctx context.Context, a auth.Actor, tutorID uuid.UUID, p ListHonorParams) ([]HonorListItem, int64, error)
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

	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	items, total, err := h.svc.GetListHonorTutor(r.Context(), actor, tutorID, paramsListHonor(r, paging))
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
	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body CreateHonorRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.CreateHonor(r.Context(), actor.UserID, body)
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

	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.GetDetailHonor(r.Context(), actor, id)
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
	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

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

	detail, err := h.svc.UbahStatusHonor(r.Context(), actor.UserID, id, body)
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
	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	body, err := bacaFormPembayaran(w, r)
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.CatatPembayaran(r.Context(), actor.UserID, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Pembayaran berhasil dicatat", detail)
}

func bacaFormPembayaran(w http.ResponseWriter, r *http.Request) (CatatPembayaranRequest, error) {
	rc := http.NewResponseController(w)
	batas := time.Now().Add(batasWaktuUpload)
	_ = rc.SetReadDeadline(batas)
	_ = rc.SetWriteDeadline(batas)

	r.Body = http.MaxBytesReader(w, r.Body, maksRequestBukti)
	if err := r.ParseMultipartForm(memoriMultipart); err != nil {
		var sizeErr *http.MaxBytesError
		switch {
		case errors.As(err, &sizeErr):
			return CatatPembayaranRequest{}, buktiTerlaluBesar(err)
		case errors.Is(err, http.ErrNotMultipart):
			return CatatPembayaranRequest{}, httpx.BadRequest("Request harus berupa multipart/form-data", err)
		}
		return CatatPembayaranRequest{}, httpx.BadRequest("Form tidak valid", err)
	}

	form := r.MultipartForm
	for _, k := range slices.Sorted(maps.Keys(form.File)) {
		if k != "bukti" {
			return CatatPembayaranRequest{}, httpx.BadRequest(fmt.Sprintf("Field %s tidak dikenal", k), nil)
		}
	}

	body := CatatPembayaranRequest{Bukti: form.File["bukti"]}
	for _, k := range slices.Sorted(maps.Keys(form.Value)) {
		nilai := form.Value[k][0]
		switch k {
		case "honor_id":
			body.HonorID = nilai
		case "jumlah":
			if nilai = strings.TrimSpace(nilai); nilai == "" {
				continue
			}
			jumlah, err := decimal.NewFromString(nilai)
			if err != nil {
				return CatatPembayaranRequest{}, httpx.BadRequest("Field jumlah berisi tipe data yang tidak valid", err)
			}
			body.Jumlah = &jumlah
		case "tanggal_bayar":
			body.TanggalBayar = nilai
		case "catatan":
			body.Catatan = nilai
		case "bukti":
			return CatatPembayaranRequest{}, httpx.BadRequest("Bukti pembayaran harus berupa file", nil)
		default:
			return CatatPembayaranRequest{}, httpx.BadRequest(fmt.Sprintf("Field %s tidak dikenal", k), nil)
		}
	}
	return body, nil
}

func pathUUID(r *http.Request, nama string) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue(nama))
	if err != nil {
		return uuid.Nil, httpx.BadRequest(fmt.Sprintf("Path %s tidak valid", nama), err)
	}
	return id, nil
}
