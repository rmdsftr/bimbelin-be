package laporan

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/helpers/pagination"
	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
)

const batasTulisNarasi = 3 * time.Minute

type service interface {
	SiapkanNarasi(ctx context.Context, body NarasiRequest) (NarasiSiap, error)
	TulisNarasi(ctx context.Context, siap NarasiSiap, kirim func(teks string) error) (string, error)
	CreateLaporan(ctx context.Context, createdBy uuid.UUID, body CreateLaporanRequest) (DetailLaporan, error)
	GetListLaporanSiswa(ctx context.Context, siswaID uuid.UUID, p ListLaporanParams) ([]DetailLaporan, int64, error)
	UbahLaporan(ctx context.Context, id uuid.UUID, body UbahLaporanRequest) (DetailLaporan, error)
	HapusLaporan(ctx context.Context, userID, id uuid.UUID) error
	UbahStatusLaporan(ctx context.Context, userID, id uuid.UUID, body UbahStatusLaporanRequest) (DetailLaporan, error)
	DownloadPDF(ctx context.Context, id uuid.UUID) (FilePDF, error)
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h *Handler) GenerateNarasi(w http.ResponseWriter, r *http.Request) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(batasTulisNarasi))

	var body NarasiRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	siap, err := h.svc.SiapkanNarasi(r.Context(), body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.MulaiStream(w)
	if err := httpx.WriteEvent(w, "nilai", NilaiLaporan{Pertemuan: siap.nilai}); err != nil {
		slog.InfoContext(r.Context(), "generate narasi berhenti, koneksi client terputus", slog.Any("error", err))
		return
	}

	narasi, err := h.svc.TulisNarasi(r.Context(), siap, func(teks string) error {
		return httpx.WriteEvent(w, "teks", PotonganNarasi{Teks: teks})
	})
	if r.Context().Err() != nil {
		slog.InfoContext(r.Context(), "generate narasi berhenti, koneksi client terputus", slog.Any("error", err))
		return
	}
	if err != nil {
		_ = httpx.WriteErrorEvent(w, r, err)
		return
	}
	_ = httpx.WriteEvent(w, "selesai", NarasiAI{Narasi: narasi})
}

func (h *Handler) CreateLaporan(w http.ResponseWriter, r *http.Request) {
	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body CreateLaporanRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.CreateLaporan(r.Context(), actor.UserID, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Laporan berhasil dibuat", detail)
}

func (h *Handler) ListLaporanSiswa(w http.ResponseWriter, r *http.Request) {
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
	items, total, err := h.svc.GetListLaporanSiswa(r.Context(), siswaID, ListLaporanParams{
		MapelID:       q.Get("mapel_id"),
		Status:        q.Get("status"),
		TanggalDari:   q.Get("tanggal_dari"),
		TanggalSampai: q.Get("tanggal_sampai"),
		Urutan:        q.Get("urutan"),
		Paging:        paging,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List laporan siswa berhasil diambil", pagination.NewPage(items, total, paging))
}

func (h *Handler) UbahLaporan(w http.ResponseWriter, r *http.Request) {
	id, err := laporanIDDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body UbahLaporanRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.UbahLaporan(r.Context(), id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Laporan berhasil diubah", detail)
}

func (h *Handler) UbahStatusLaporan(w http.ResponseWriter, r *http.Request) {
	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	id, err := laporanIDDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body UbahStatusLaporanRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.UbahStatusLaporan(r.Context(), actor.UserID, id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Laporan berhasil difinalkan", detail)
}

func (h *Handler) HapusLaporan(w http.ResponseWriter, r *http.Request) {
	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	id, err := laporanIDDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.HapusLaporan(r.Context(), actor.UserID, id); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Laporan berhasil dihapus", nil)
}

func (h *Handler) DownloadPDF(w http.ResponseWriter, r *http.Request) {
	id, err := laporanIDDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	file, err := h.svc.DownloadPDF(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="`+file.Nama+`"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(file.Isi)))
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(file.Isi); err != nil {
		slog.InfoContext(r.Context(), "kirim pdf laporan berhenti", slog.Any("error", err))
	}
}

func laporanIDDari(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue("laporan_id"))
	if err != nil {
		return uuid.Nil, httpx.BadRequest("Path laporan_id tidak valid", err)
	}
	return id, nil
}
