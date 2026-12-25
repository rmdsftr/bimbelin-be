package pertemuan

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
	"bimbelin/internal/platform/pagination"
)

type service interface {
	CreatePertemuan(ctx context.Context, createdBy uuid.UUID, body CreatePertemuanRequest) (Pertemuan, error)
	GetListPertemuan(ctx context.Context, p ListPertemuanParams) ([]PertemuanListItem, int64, error)
	GetDetailPertemuan(ctx context.Context, id uuid.UUID) (DetailPertemuan, error)
	GetDetailPertemuanPengajar(ctx context.Context, tutorID, id uuid.UUID) (DetailPertemuanPengajar, error)
	SimpanMateriPertemuan(ctx context.Context, a Aktor, id uuid.UUID, body SimpanMateriRequest) ([]DetailMateri, error)
	TambahSiswaPertemuan(ctx context.Context, id uuid.UUID, body TambahSiswaRequest) (DetailPertemuan, error)
	HapusSiswaPertemuan(ctx context.Context, id, siswaID uuid.UUID) (DetailPertemuan, error)
	UbahSiswaPertemuan(ctx context.Context, id, siswaID uuid.UUID, body UbahSiswaRequest) (DetailPertemuan, error)
	UbahTutorPertemuan(ctx context.Context, id, tutorID uuid.UUID, body UbahTutorRequest) (DetailPertemuan, error)
	HapusTutorPertemuan(ctx context.Context, id, tutorID uuid.UUID) (DetailPertemuan, error)
	TambahTutorPertemuan(ctx context.Context, id uuid.UUID, body TambahTutorRequest) (DetailPertemuan, error)
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h *Handler) CreatePertemuan(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		httpx.WriteError(w, r, httpx.Unauthorized("Kamu belum login", nil))
		return
	}

	userID, err := uuid.Parse(p.UserID)
	if err != nil {
		httpx.WriteError(w, r, httpx.Unauthorized("Token tidak valid", err))
		return
	}

	var body CreatePertemuanRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	created, err := h.svc.CreatePertemuan(r.Context(), userID, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Pertemuan berhasil dibuat", created)
}

func (h *Handler) ListPertemuan(w http.ResponseWriter, r *http.Request) {
	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	q := r.URL.Query()
	items, total, err := h.svc.GetListPertemuan(r.Context(), ListPertemuanParams{
		TanggalDari:   q.Get("tanggal_dari"),
		TanggalSampai: q.Get("tanggal_sampai"),
		Status:        q["status"],
		MapelID:       q.Get("mapel_id"),
		Search:        q.Get("search"),
		Urutan:        q.Get("urutan"),
		Paging:        paging,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List pertemuan berhasil diambil", pagination.NewPage(items, total, paging))
}

func (h *Handler) DetailPertemuan(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path id tidak valid", err))
		return
	}

	a, err := aktorDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if a.IsOwner {
		detail, err := h.svc.GetDetailPertemuan(r.Context(), id)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		httpx.WriteResponse(w, http.StatusOK, "Detail pertemuan berhasil diambil", detail)
		return
	}

	detail, err := h.svc.GetDetailPertemuanPengajar(r.Context(), a.UserID, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteResponse(w, http.StatusOK, "Detail pertemuan berhasil diambil", detail)
}

func (h *Handler) SimpanMateriPertemuan(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path id tidak valid", err))
		return
	}

	a, err := aktorDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body SimpanMateriRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	materi, err := h.svc.SimpanMateriPertemuan(r.Context(), a, id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Materi pertemuan berhasil disimpan", materi)
}

func (h *Handler) TambahSiswaPertemuan(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path id tidak valid", err))
		return
	}

	var body TambahSiswaRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.TambahSiswaPertemuan(r.Context(), id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Siswa berhasil ditambahkan ke pertemuan", detail)
}

func (h *Handler) HapusSiswaPertemuan(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path id tidak valid", err))
		return
	}

	siswaID, err := uuid.Parse(r.PathValue("siswa_id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path siswa_id tidak valid", err))
		return
	}

	detail, err := h.svc.HapusSiswaPertemuan(r.Context(), id, siswaID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Siswa berhasil dihapus dari pertemuan", detail)
}

func (h *Handler) UbahSiswaPertemuan(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path id tidak valid", err))
		return
	}

	siswaID, err := uuid.Parse(r.PathValue("siswa_id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path siswa_id tidak valid", err))
		return
	}

	var body UbahSiswaRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.UbahSiswaPertemuan(r.Context(), id, siswaID, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Data siswa pertemuan berhasil diubah", detail)
}

func (h *Handler) UbahTutorPertemuan(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path id tidak valid", err))
		return
	}

	tutorID, err := uuid.Parse(r.PathValue("tutor_id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path tutor_id tidak valid", err))
		return
	}

	var body UbahTutorRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.UbahTutorPertemuan(r.Context(), id, tutorID, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Honor pengajar berhasil diubah", detail)
}

func (h *Handler) HapusTutorPertemuan(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path id tidak valid", err))
		return
	}

	tutorID, err := uuid.Parse(r.PathValue("tutor_id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path tutor_id tidak valid", err))
		return
	}

	detail, err := h.svc.HapusTutorPertemuan(r.Context(), id, tutorID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Pengajar berhasil dihapus dari pertemuan", detail)
}

func (h *Handler) TambahTutorPertemuan(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path id tidak valid", err))
		return
	}

	var body TambahTutorRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.TambahTutorPertemuan(r.Context(), id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Pengajar berhasil ditambahkan ke pertemuan", detail)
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
