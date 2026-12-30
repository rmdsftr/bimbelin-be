package tutoring

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"bimbelin/internal/helpers/pagination"
	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/identity"
	"bimbelin/internal/platform/middleware/auth"
)

type service interface {
	TambahTutorMapel(ctx context.Context, aktorID uuid.UUID, body TambahTutorMapelRequest) (HasilTambahTutor, error)
	GetListTutorMapel(ctx context.Context, p ListTutorMapelParams) ([]MapelTutor, int64, error)
	HapusTutorMapel(ctx context.Context, aktorID uuid.UUID, mapelID int64, userID uuid.UUID) error
	TambahSiswaTutor(ctx context.Context, aktorID uuid.UUID, body TambahSiswaTutorRequest) (HasilTambahTutor, error)
	HapusSiswaTutor(ctx context.Context, aktorID, siswaID uuid.UUID, mapelID int64, tutorID uuid.UUID) error
	GetListPertemuanTutor(ctx context.Context, a identity.Actor, tutorID uuid.UUID, p ListPertemuanTutorParams) ([]PertemuanTutor, int64, error)
	GetListMapelTutor(ctx context.Context, a identity.Actor, tutorID uuid.UUID, paging pagination.Params) ([]MapelPerTutor, int64, error)
	GetListSiswaTutor(ctx context.Context, a identity.Actor, f SiswaTutorFilter) ([]SiswaPerTutor, int64, error)
	GetListCalonSiswa(ctx context.Context, f CalonSiswaFilter) ([]CalonSiswa, int64, error)
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h *Handler) TambahTutorMapel(w http.ResponseWriter, r *http.Request) {
	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body TambahTutorMapelRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	hasil, err := h.svc.TambahTutorMapel(r.Context(), actor.UserID, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Tutor berhasil ditambahkan ke mapel", hasil)
}

func (h *Handler) ListTutorMapel(w http.ResponseWriter, r *http.Request) {
	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	q := r.URL.Query()
	items, total, err := h.svc.GetListTutorMapel(r.Context(), ListTutorMapelParams{
		Search:  q.Get("search"),
		Status:  q.Get("status"),
		MapelID: q.Get("mapel_id"),
		Paging:  paging,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List tutor mapel berhasil diambil", pagination.NewPage(items, total, paging))
}

func (h *Handler) ListMapelTutor(w http.ResponseWriter, r *http.Request) {
	tutorID, err := uuid.Parse(r.PathValue("tutor_id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path tutor_id tidak valid", err))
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

	items, total, err := h.svc.GetListMapelTutor(r.Context(), actor, tutorID, paging)
	if err != nil {
		httpx.WriteError(w, r, errorTutor(err))
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List mapel tutor berhasil diambil", pagination.NewPage(items, total, paging))
}

func (h *Handler) HapusTutorMapel(w http.ResponseWriter, r *http.Request) {
	mapelID, err := httpx.PathInt64(r, "mapel_id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	tutorID, err := uuid.Parse(r.PathValue("tutor_id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path tutor_id tidak valid", err))
		return
	}

	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.HapusTutorMapel(r.Context(), actor.UserID, mapelID, tutorID); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Tutor berhasil dihapus dari mapel", nil)
}

func (h *Handler) TambahSiswaTutor(w http.ResponseWriter, r *http.Request) {
	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body TambahSiswaTutorRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	hasil, err := h.svc.TambahSiswaTutor(r.Context(), actor.UserID, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Tutor berhasil ditambahkan ke siswa", hasil)
}

func (h *Handler) HapusSiswaTutor(w http.ResponseWriter, r *http.Request) {
	siswaID, err := httpx.PathUUID(r, "siswa_id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	mapelID, err := httpx.PathInt64(r, "mapel_id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	tutorID, err := httpx.PathUUID(r, "tutor_id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.HapusSiswaTutor(r.Context(), actor.UserID, siswaID, mapelID, tutorID); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Tutor berhasil dihapus dari siswa", nil)
}

func (h *Handler) ListPertemuanTutor(w http.ResponseWriter, r *http.Request) {
	tutorID, err := uuid.Parse(r.PathValue("tutor_id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path tutor_id tidak valid", err))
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

	q := r.URL.Query()
	items, total, err := h.svc.GetListPertemuanTutor(r.Context(), actor, tutorID, ListPertemuanTutorParams{
		TanggalDari:   q.Get("tanggal_dari"),
		TanggalSampai: q.Get("tanggal_sampai"),
		Status:        q["status"],
		MapelID:       q.Get("mapel_id"),
		Search:        q.Get("search"),
		Urutan:        q.Get("urutan"),
		Paging:        paging,
	})
	if err != nil {
		httpx.WriteError(w, r, errorTutor(err))
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List pertemuan tutor berhasil diambil", pagination.NewPage(items, total, paging))
}

func (h *Handler) ListSiswaTutor(w http.ResponseWriter, r *http.Request) {
	tutorID, err := httpx.PathUUID(r, "tutor_id")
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

	mapelID, err := httpx.QueryInt64(r, "mapel_id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	items, total, err := h.svc.GetListSiswaTutor(r.Context(), actor, SiswaTutorFilter{
		TutorID: tutorID,
		Search:  httpx.QueryString(r, "search"),
		MapelID: mapelID,
		Jenjang: httpx.QueryString(r, "jenjang"),
		Paging:  paging,
	})
	if err != nil {
		httpx.WriteError(w, r, errorTutor(err))
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List siswa tutor berhasil diambil", pagination.NewPage(items, total, paging))
}

func (h *Handler) ListCalonSiswa(w http.ResponseWriter, r *http.Request) {
	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	mapelID, err := httpx.PathInt64(r, "mapel_id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	items, total, err := h.svc.GetListCalonSiswa(r.Context(), CalonSiswaFilter{
		TutorID: actor.UserID,
		MapelID: mapelID,
		Search:  httpx.QueryString(r, "search"),
		Paging:  paging,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "List calon siswa berhasil diambil", pagination.NewPage(items, total, paging))
}
