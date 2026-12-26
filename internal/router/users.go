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
	mux.Handle("GET /users/{id}", g.owner(h.DetailUser))
	mux.Handle("PATCH /users/status/{user_id}", g.owner(h.UbahStatusUser))
	mux.Handle("PATCH /users/role/{user_id}", g.owner(h.UbahRoleUser))
	mux.Handle("PATCH /users/data/{user_id}", g.login(h.UbahDataUser))
	mux.Handle("PATCH /users/foto/{user_id}", g.login(h.UbahFotoUser))
	mux.Handle("DELETE /users/foto/{user_id}", g.login(h.HapusFotoUser))
	mux.Handle("DELETE /users/{user_id}", g.owner(h.DeleteUser))
}
