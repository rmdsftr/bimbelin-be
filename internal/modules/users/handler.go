package users

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
	"bimbelin/internal/platform/pagination"
)

type service interface {
	GetProfile(ctx context.Context, id uuid.UUID) (Profile, error)
	GetDetailUser(ctx context.Context, id uuid.UUID) (DetailUser, error)
	UbahStatusUser(ctx context.Context, aktorID, id uuid.UUID, body UbahStatusUserRequest) (DetailUser, error)
	UbahRoleUser(ctx context.Context, aktorID, id uuid.UUID, body UbahRoleUserRequest) (DetailUser, error)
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
	UserID string  `json:"user_id"`
	Nama   string  `json:"nama"`
	Email  string  `json:"email"`
	Role   string  `json:"role"`
	Foto   *string `json:"foto"`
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
		UserID: profile.ID.String(),
		Nama:   profile.Nama,
		Email:  profile.Email,
		Role:   profile.Role,
		Foto:   profile.Foto,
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
