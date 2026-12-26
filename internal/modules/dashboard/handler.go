package dashboard

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
)

type service interface {
	GetRingkasan(ctx context.Context) (Ringkasan, error)
	GetJadwal(ctx context.Context) (Jadwal, error)
	GetTindakLanjut(ctx context.Context) (TindakLanjut, error)
	GetKeuangan(ctx context.Context) (Keuangan, error)
	GetGrafik(ctx context.Context) ([]GrafikBulan, error)
	GetRingkasanTutor(ctx context.Context, tutorID uuid.UUID) (Ringkasan, error)
	GetJadwalTutor(ctx context.Context, tutorID uuid.UUID) (Jadwal, error)
	GetTindakLanjutTutor(ctx context.Context, tutorID uuid.UUID) (TindakLanjutTutor, error)
	GetHonorTutor(ctx context.Context, tutorID uuid.UUID) (HonorTutor, error)
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h *Handler) Ringkasan(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.GetRingkasan(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Ringkasan dashboard berhasil diambil", data)
}

func (h *Handler) Jadwal(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.GetJadwal(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Jadwal dashboard berhasil diambil", data)
}

func (h *Handler) TindakLanjut(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.GetTindakLanjut(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Tindak lanjut dashboard berhasil diambil", data)
}

func (h *Handler) Keuangan(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.GetKeuangan(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Keuangan dashboard berhasil diambil", data)
}

func (h *Handler) Grafik(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.GetGrafik(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Grafik dashboard berhasil diambil", data)
}

func (h *Handler) RingkasanTutor(w http.ResponseWriter, r *http.Request) {
	tutorID, err := akunDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	data, err := h.svc.GetRingkasanTutor(r.Context(), tutorID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Ringkasan dashboard tutor berhasil diambil", data)
}

func (h *Handler) JadwalTutor(w http.ResponseWriter, r *http.Request) {
	tutorID, err := akunDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	data, err := h.svc.GetJadwalTutor(r.Context(), tutorID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Jadwal dashboard tutor berhasil diambil", data)
}

func (h *Handler) TindakLanjutTutor(w http.ResponseWriter, r *http.Request) {
	tutorID, err := akunDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	data, err := h.svc.GetTindakLanjutTutor(r.Context(), tutorID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Tindak lanjut dashboard tutor berhasil diambil", data)
}

func (h *Handler) HonorTutor(w http.ResponseWriter, r *http.Request) {
	tutorID, err := akunDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	data, err := h.svc.GetHonorTutor(r.Context(), tutorID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Honor dashboard tutor berhasil diambil", data)
}

func akunDari(r *http.Request) (uuid.UUID, error) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		return uuid.Nil, httpx.Unauthorized("Kamu belum login", nil)
	}
	id, err := uuid.Parse(p.UserID)
	if err != nil {
		return uuid.Nil, httpx.Unauthorized("Token tidak valid", err)
	}
	return id, nil
}
