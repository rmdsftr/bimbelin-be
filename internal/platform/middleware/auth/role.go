package auth

import (
	"net/http"
	"slices"

	"bimbelin/internal/platform/httpx"
)

const (
	RoleOwner = "owner"
	RoleTutor = "tutor"
)

func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := FromContext(r.Context())
			if !ok {
				httpx.WriteError(w, r, httpx.Unauthorized("Kamu belum login", nil))
				return
			}

			if !slices.Contains(roles, p.Role) {
				httpx.WriteError(w, r, httpx.Forbidden("Kamu tidak punya akses ke fitur ini"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
