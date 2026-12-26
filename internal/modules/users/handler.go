package users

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

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
	"bimbelin/internal/platform/pagination"
)

const (
	batasWaktuUpload = 2 * time.Minute
	memoriMultipart  = 10 << 20
	maksRequestFoto  = maksUkuranFoto + 1<<20
)

type service interface {
	GetProfile(ctx context.Context, id uuid.UUID) (Profile, error)
	GetDetailUser(ctx context.Context, id uuid.UUID) (DetailUser, error)
	UbahStatusUser(ctx context.Context, aktorID, id uuid.UUID, body UbahStatusUserRequest) (DetailUser, error)
	UbahRoleUser(ctx context.Context, aktorID, id uuid.UUID, body UbahRoleUserRequest) (DetailUser, error)
	UbahDataUser(ctx context.Context, id uuid.UUID, body UbahDataUserRequest) (DetailUser, error)
	UbahFotoUser(ctx context.Context, id uuid.UUID, in UbahFotoUserInput) (DetailUser, error)
	HapusFotoUser(ctx context.Context, id uuid.UUID) (DetailUser, error)
	DeleteUser(ctx context.Context, aktorID, id uuid.UUID) error
	GetListUsers(ctx context.Context, p ListParams) ([]User, int64, error)
	CreateUser(ctx context.Context, body CreateUserRequest) (User, error)
	GetRingkasan(ctx context.Context) (RingkasanUsers, error)
}

type Handler struct {
	svc service
}

func NewHandler(s service) *Handler {
	return &Handler{
		svc: s,
	}
}

type meResponse struct {
	UserID        string     `json:"user_id"`
	Nama          string     `json:"nama"`
	Email         string     `json:"email"`
	Role          string     `json:"role"`
	Foto          *string    `json:"foto"`
	NoHp          *string    `json:"no_hp"`
	NamaBank      *string    `json:"nama_bank"`
	NoRekening    *string    `json:"no_rekening"`
	PunyaPassword bool       `json:"punya_password"`
	LastLoginAt   *time.Time `json:"last_login_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		httpx.WriteError(w, r, httpx.Unauthorized("Kamu belum login", nil))
		return
	}

	id, err := uuid.Parse(p.UserID)
	if err != nil {
		httpx.WriteError(w, r, httpx.Unauthorized("Token tidak valid", err))
		return
	}

	profile, err := h.svc.GetProfile(r.Context(), id)
	if errors.Is(err, ErrUserNotFound) {
		httpx.WriteError(w, r, httpx.NotFound("Data pengguna tidak ditemukan", err))
		return
	}
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Data pengguna", meResponse{
		UserID:        profile.ID.String(),
		Nama:          profile.Nama,
		Email:         profile.Email,
		Role:          profile.Role,
		Foto:          profile.Foto,
		NoHp:          profile.NoHp,
		NamaBank:      profile.NamaBank,
		NoRekening:    profile.NoRekening,
		PunyaPassword: profile.PunyaPassword,
		LastLoginAt:   profile.LastLoginAt,
		CreatedAt:     profile.CreatedAt,
	})
}

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	paging, err := pagination.FromRequest(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	users, total, err := h.svc.GetListUsers(r.Context(), ListParams{
		Search: q.Get("search"),
		Role:   strings.TrimSpace(q.Get("role")),
		Status: strings.TrimSpace(q.Get("status")),
		Paging: paging,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	items := make([]userListItemResponse, 0, len(users))
	for _, u := range users {
		items = append(items, toUserListItem(u))
	}

	httpx.WriteResponse(w, http.StatusOK, "Daftar akun", pagination.NewPage(items, total, paging))
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var body CreateUserRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	u, err := h.svc.CreateUser(r.Context(), body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Akun berhasil didaftarkan", toUserListItem(u))
}

func toUserListItem(u User) userListItemResponse {
	status := "nonaktif"
	if u.IsActive {
		status = "aktif"
	}
	return userListItemResponse{
		UserID: u.ID.String(),
		Nama:   u.Nama,
		Email:  u.Email,
		Role:   u.Role,
		Foto:   u.Foto,
		Status: status,
	}
}

func (h *Handler) DetailUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path id tidak valid", err))
		return
	}

	d, err := h.svc.GetDetailUser(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Detail akun berhasil diambil", toDetailUser(d))
}

func (h *Handler) UbahStatusUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("user_id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path user_id tidak valid", err))
		return
	}

	aktorID, err := aktorDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body UbahStatusUserRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	d, err := h.svc.UbahStatusUser(r.Context(), aktorID, id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	pesan := "Akun berhasil dinonaktifkan"
	if d.IsActive {
		pesan = "Akun berhasil diaktifkan"
	}
	httpx.WriteResponse(w, http.StatusOK, pesan, toDetailUser(d))
}

func (h *Handler) UbahRoleUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("user_id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path user_id tidak valid", err))
		return
	}

	aktorID, err := aktorDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body UbahRoleUserRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	d, err := h.svc.UbahRoleUser(r.Context(), aktorID, id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Role akun berhasil diubah", toDetailUser(d))
}

func (h *Handler) UbahDataUser(w http.ResponseWriter, r *http.Request) {
	id, err := idProfilSendiri(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body UbahDataUserRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	d, err := h.svc.UbahDataUser(r.Context(), id, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Data profil berhasil diubah", toDetailUser(d))
}

func (h *Handler) UbahFotoUser(w http.ResponseWriter, r *http.Request) {
	id, err := idProfilSendiri(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	in, err := bacaFormFoto(w, r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	d, err := h.svc.UbahFotoUser(r.Context(), id, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Foto profil berhasil diubah", toDetailUser(d))
}

func (h *Handler) HapusFotoUser(w http.ResponseWriter, r *http.Request) {
	id, err := idProfilSendiri(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	d, err := h.svc.HapusFotoUser(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Foto profil berhasil dihapus", toDetailUser(d))
}

func idProfilSendiri(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue("user_id"))
	if err != nil {
		return uuid.Nil, httpx.BadRequest("Path user_id tidak valid", err)
	}

	aktorID, err := aktorDari(r)
	if err != nil {
		return uuid.Nil, err
	}
	if aktorID != id {
		return uuid.Nil, httpx.Forbidden("Kamu hanya bisa mengubah profilmu sendiri")
	}
	return id, nil
}

func bacaFormFoto(w http.ResponseWriter, r *http.Request) (UbahFotoUserInput, error) {
	rc := http.NewResponseController(w)
	batas := time.Now().Add(batasWaktuUpload)
	_ = rc.SetReadDeadline(batas)
	_ = rc.SetWriteDeadline(batas)

	r.Body = http.MaxBytesReader(w, r.Body, maksRequestFoto)
	if err := r.ParseMultipartForm(memoriMultipart); err != nil {
		var sizeErr *http.MaxBytesError
		switch {
		case errors.As(err, &sizeErr):
			return UbahFotoUserInput{}, fotoTerlaluBesar(err)
		case errors.Is(err, http.ErrNotMultipart):
			return UbahFotoUserInput{}, httpx.BadRequest("Request harus berupa multipart/form-data", err)
		}
		return UbahFotoUserInput{}, httpx.BadRequest("Form tidak valid", err)
	}

	form := r.MultipartForm
	if teks := slices.Sorted(maps.Keys(form.Value)); len(teks) > 0 {
		if teks[0] == "foto" {
			return UbahFotoUserInput{}, httpx.BadRequest("Foto harus berupa file", nil)
		}
		return UbahFotoUserInput{}, httpx.BadRequest(fmt.Sprintf("Field %s tidak dikenal", teks[0]), nil)
	}
	for _, k := range slices.Sorted(maps.Keys(form.File)) {
		if k != "foto" {
			return UbahFotoUserInput{}, httpx.BadRequest(fmt.Sprintf("Field %s tidak dikenal", k), nil)
		}
	}
	return UbahFotoUserInput{Foto: form.File["foto"]}, nil
}

func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("user_id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("Path user_id tidak valid", err))
		return
	}

	aktorID, err := aktorDari(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	if err := h.svc.DeleteUser(r.Context(), aktorID, id); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Akun berhasil dihapus", nil)
}

func aktorDari(r *http.Request) (uuid.UUID, error) {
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

func toDetailUser(d DetailUser) detailUserResponse {
	status := "nonaktif"
	if d.IsActive {
		status = "aktif"
	}
	return detailUserResponse{
		UserID:          d.ID.String(),
		Nama:            d.Nama,
		Email:           d.Email,
		Role:            d.Role,
		Foto:            d.Foto,
		NoHp:            d.NoHp,
		NamaBank:        d.NamaBank,
		NoRekening:      d.NoRekening,
		Status:          status,
		PunyaPassword:   d.PunyaPassword,
		GoogleTerhubung: d.GoogleTerhubung,
		LastLoginAt:     d.LastLoginAt,
		CreatedAt:       d.CreatedAt,
		UpdatedAt:       d.UpdatedAt,
	}
}

func (h *Handler) RingkasanUsers(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.GetRingkasan(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Ringkasan akun berhasil diambil", data)
}
