package router

import (
	"net/http"

	"bimbelin/internal/modules/users"
)

func userRoutes(mux *http.ServeMux, g guards, h *users.Handler) {
	mux.Handle("GET /me", g.login(h.Me))
}
