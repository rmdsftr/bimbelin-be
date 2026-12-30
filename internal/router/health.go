package router

import (
	"net/http"

	"bimbelin/internal/modules/health"
	"bimbelin/internal/platform/middleware/recovery"
	"bimbelin/internal/platform/middleware/requestid"
)

func healthRoutes(mux *http.ServeMux, l limits, h *health.Handler) {
	mux.Handle("GET /health", requestid.New(recovery.New(l.global(http.HandlerFunc(h.Cek)))))
}
