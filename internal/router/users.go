package router

import (
	"net/http"

	"bimbelin/internal/modules/users"
)

func userRoutes(mux *http.ServeMux, g guards, h *users.Handler) {
	mux.Handle("GET /me", g.login(h.Me))
	mux.Handle("GET /users", g.owner(h.ListUsers))
	mux.Handle("POST /users", g.owner(h.CreateUser))
	mux.Handle("GET /users/ringkasan", g.owner(h.RingkasanUsers))
}
