package users

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
)

type service interface {
	GetProfile(ctx context.Context, id uuid.UUID) (Profile, error)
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
