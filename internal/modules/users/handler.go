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

func (h *Handler) RingkasanUsers(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.GetRingkasan(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Ringkasan akun berhasil diambil", data)
}
