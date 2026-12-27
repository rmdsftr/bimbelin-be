package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/identity"
)

type contextKey struct{}

var ErrUserNotFound = errors.New("user tidak ditemukan")

type User struct {
	WebSessionID string
	Role         string
	IsActive     bool
}

type UserStore interface {
	GetSession(ctx context.Context, id uuid.UUID) (User, error)
}

func New(tokens *Token, store UserStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(accessCookie)
			if err != nil {
				httpx.WriteError(w, r, httpx.Unauthorized("Kamu belum login", err))
				return
			}

			claims, err := tokens.BacaAccessToken(c.Value)
			if errors.Is(err, jwt.ErrTokenExpired) {
				httpx.WriteError(w, r, httpx.TokenExpired("Sesi habis, perbarui token", err))
				return
			}
			if err != nil {
				clearAccessCookie(w)
				httpx.WriteError(w, r, httpx.Unauthorized("Token tidak valid", err))
				return
			}

			if err := CekSesi(r.Context(), store, claims.Payload); err != nil {
				tolak(w, r, err)
				return
			}

			ctx := context.WithValue(r.Context(), contextKey{}, claims.Payload)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func Refresh(ctx context.Context, tokens *Token, store UserStore, refreshToken string) (TokenPair, error) {
	claims, err := tokens.BacaRefreshToken(refreshToken)
	if err != nil {
		return TokenPair{}, httpx.Unauthorized("Sesi habis, silakan login kembali", err)
	}

	if err := CekSesi(ctx, store, claims.Payload); err != nil {
		return TokenPair{}, err
	}

	pair, err := tokens.BuatToken(claims.Payload)
	if err != nil {
		return TokenPair{}, httpx.InternalError("Gagal membuat token", err)
	}
	return pair, nil
}

func FromContext(ctx context.Context) (Payload, bool) {
	p, ok := ctx.Value(contextKey{}).(Payload)
	return p, ok
}

type Actor = identity.Actor

func CurrentUser(r *http.Request) (Actor, error) {
	p, ok := FromContext(r.Context())
	if !ok {
		return Actor{}, httpx.Unauthorized("Kamu belum login", nil)
	}
	id, err := uuid.Parse(p.UserID)
	if err != nil {
		return Actor{}, httpx.Unauthorized("Token tidak valid", err)
	}
	return Actor{UserID: id, IsOwner: p.Role == RoleOwner}, nil
}

func CekSesi(ctx context.Context, store UserStore, payload Payload) error {
	userID, err := uuid.Parse(payload.UserID)
	if err != nil {
		return httpx.Unauthorized("Token tidak valid", err)
	}

	user, err := store.GetSession(ctx, userID)
	if errors.Is(err, ErrUserNotFound) {
		return httpx.Unauthorized("Akun tidak ditemukan", err)
	}
	if err != nil {
		return err
	}

	if user.WebSessionID == "" {
		return httpx.Unauthorized("Sesi berakhir, silakan login kembali", nil)
	}

	if user.WebSessionID != payload.WebSessionID {
		return httpx.Unauthorized("Sesi berakhir. Kamu sedang login di perangkat lain", nil)
	}

	if !user.IsActive {
		return httpx.Unauthorized("Sesi berakhir. Status akun kamu nonaktif", nil)
	}

	if user.Role != payload.Role {
		return httpx.Unauthorized("Sesi berakhir. Role tidak sesuai", nil)
	}

	return nil
}

func tolak(w http.ResponseWriter, r *http.Request, err error) {
	var ae *httpx.AppError
	if errors.As(err, &ae) && ae.Status == httpx.ErrUnauthorized {
		ClearCookies(w)
	}
	httpx.WriteError(w, r, err)
}
