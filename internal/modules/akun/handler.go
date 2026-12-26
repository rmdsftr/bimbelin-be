package akun

import (
	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
	"context"
	"errors"
	"net/http"
)

type service interface {
	LoginbyEmail(ctx context.Context, body LoginEmail) (LoginResult, error)
	LoginByGoogle(ctx context.Context, body LoginGoogle) (LoginResult, error)
	Refresh(ctx context.Context, refreshToken string) (auth.TokenPair, error)
	Logout(ctx context.Context, refreshToken string) error
	GantiPassword(ctx context.Context, p auth.Payload, body GantiPasswordRequest) (bool, error)
}

type Handler struct {
	svc service
}

func NewHandler(s service) *Handler {
	return &Handler{
		svc: s,
	}
}

func (h *Handler) LoginEmail(w http.ResponseWriter, r *http.Request) {
	var req LoginEmail
	if err := httpx.BindBody(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	res, err := h.svc.LoginbyEmail(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	auth.SetCookies(w, res.Tokens)
	httpx.WriteResponse(w, http.StatusOK, "Login berhasil", loginResponse{
		UserID: res.UserID,
		Nama:   res.Nama,
		Role:   res.Role,
	})
}

func (h *Handler) LoginGoogle(w http.ResponseWriter, r *http.Request) {
	var req LoginGoogle
	if err := httpx.BindBody(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	res, err := h.svc.LoginByGoogle(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	auth.SetCookies(w, res.Tokens)
	httpx.WriteResponse(w, http.StatusOK, "Login berhasil", loginResponse{
		UserID: res.UserID,
		Nama:   res.Nama,
		Role:   res.Role,
	})
}

func (h *Handler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	rt, err := auth.RefreshTokenFromCookie(r)
	if err != nil {
		writeAuthError(w, r, err)
		return
	}

	pair, err := h.svc.Refresh(r.Context(), rt)
	if err != nil {
		writeAuthError(w, r, err)
		return
	}

	auth.SetCookies(w, pair)
	httpx.WriteResponse(w, http.StatusOK, "Token diperbarui", nil)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if rt, err := auth.RefreshTokenFromCookie(r); err == nil {
		if err := h.svc.Logout(r.Context(), rt); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
	}

	auth.ClearCookies(w)
	httpx.WriteResponse(w, http.StatusOK, "Logout berhasil", nil)
}

func (h *Handler) GantiPassword(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		httpx.WriteError(w, r, httpx.Unauthorized("Kamu belum login", nil))
		return
	}

	var req GantiPasswordRequest
	if err := httpx.BindBody(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	sudahPunya, err := h.svc.GantiPassword(r.Context(), p, req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	pesan := "Password berhasil dibuat, silakan login kembali"
	if sudahPunya {
		pesan = "Password berhasil diganti, silakan login kembali"
	}
	auth.ClearCookies(w)
	httpx.WriteResponse(w, http.StatusOK, pesan, nil)
}

func writeAuthError(w http.ResponseWriter, r *http.Request, err error) {
	var ae *httpx.AppError
	if errors.As(err, &ae) && ae.Status == httpx.ErrUnauthorized {
		auth.ClearCookies(w)
	}
	httpx.WriteError(w, r, err)
}
