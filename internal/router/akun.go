package router

import (
	"net/http"

	"bimbelin/internal/modules/akun"
)

func akunRoutes(mux *http.ServeMux, g guards, l limits, h *akun.Handler) {
	mux.HandleFunc("POST /auth/login/email", l.login(l.loginEmail(h.LoginEmail)))
	mux.HandleFunc("POST /auth/login/google", l.login(h.LoginGoogle))
	mux.HandleFunc("POST /auth/refresh", h.RefreshToken)
	mux.HandleFunc("POST /auth/logout", h.Logout)
	mux.Handle("PATCH /auth/password", g.login(h.GantiPassword))
}
