package penilaian

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
	"bimbelin/internal/platform/pagination"
)

type service interface {
	CreatePenilaian(ctx context.Context, a Aktor, body CreatePenilaianRequest) (Penilaian, error)
	GetPenilaianPertemuan(ctx context.Context, a Aktor, pertemuanID uuid.UUID) ([]SiswaPenilaian, error)
	UbahKomponenPenilaian(ctx context.Context, a Aktor, penilaianID uuid.UUID, body UbahKomponenRequest) (PenilaianSiswa, error)
	SimpanPenilaianSiswa(ctx context.Context, a Aktor, penilaianID uuid.UUID, body SimpanPenilaianRequest) (SiswaPenilaian, error)
	SimpanKehadiran(ctx context.Context, a Aktor, pertemuanID uuid.UUID, body SimpanKehadiranRequest) ([]SiswaPenilaian, error)
	GetPenilaianSiswa(ctx context.Context, siswaID uuid.UUID, p ListPenilaianSiswaParams) ([]PertemuanPenilaianSiswa, int64, error)
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h *Handler) CreatePenilaian(w http.ResponseWriter, r *http.Request) {
	a, err := aktorDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body CreatePenilaianRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	created, err := h.svc.CreatePenilaian(r.Context(), a, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Komponen penilaian berhasil ditambahkan", created)
}

func (h *Handler) ListPenilaianPertemuan(w http.ResponseWriter, r *http.Request) {
	pertemuanID, err := uuid.Parse(r.PathValue("pertemuan_id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path pertemuan_id tidak valid", err))
		return
	}

	a, err := aktorDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	list, err := h.svc.GetPenilaianPertemuan(r.Context(), a, pertemuanID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List penilaian pertemuan berhasil diambil", list)
}

func (h *Handler) UbahKomponenPenilaian(w http.ResponseWriter, r *http.Request) {
	penilaianID, err := uuid.Parse(r.PathValue("penilaian_id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path penilaian_id tidak valid", err))
		return
	}

	a, err := aktorDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body UbahKomponenRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	hasil, err := h.svc.UbahKomponenPenilaian(r.Context(), a, penilaianID, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Komponen penilaian berhasil diperbarui", hasil)
}

func (h *Handler) SimpanPenilaianSiswa(w http.ResponseWriter, r *http.Request) {
	penilaianID, err := uuid.Parse(r.PathValue("penilaian_id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path penilaian_id tidak valid", err))
		return
	}

	a, err := aktorDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body SimpanPenilaianRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	hasil, err := h.svc.SimpanPenilaianSiswa(r.Context(), a, penilaianID, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Penilaian siswa berhasil disimpan", hasil)
}

func (h *Handler) SimpanKehadiran(w http.ResponseWriter, r *http.Request) {
	pertemuanID, err := uuid.Parse(r.PathValue("pertemuan_id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path pertemuan_id tidak valid", err))
		return
	}

	a, err := aktorDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body SimpanKehadiranRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	hasil, err := h.svc.SimpanKehadiran(r.Context(), a, pertemuanID, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Kehadiran siswa berhasil disimpan", hasil)
}

func (h *Handler) ListPenilaianSiswa(w http.ResponseWriter, r *http.Request) {
	siswaID, err := uuid.Parse(r.PathValue("siswa_id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path siswa_id tidak valid", err))
		return
	}

	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	q := r.URL.Query()
	items, total, err := h.svc.GetPenilaianSiswa(r.Context(), siswaID, ListPenilaianSiswaParams{
		MapelID:       q.Get("mapel_id"),
		TanggalDari:   q.Get("tanggal_dari"),
		TanggalSampai: q.Get("tanggal_sampai"),
		Urutan:        q.Get("urutan"),
		Paging:        paging,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List penilaian siswa berhasil diambil", pagination.NewPage(items, total, paging))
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
