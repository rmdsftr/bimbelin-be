package router

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"bimbelin/internal/modules/aktivitas"
	"bimbelin/internal/modules/akun"
	"bimbelin/internal/modules/dashboard"
	"bimbelin/internal/modules/health"
	"bimbelin/internal/modules/honor"
	"bimbelin/internal/modules/laporan"
	"bimbelin/internal/modules/master"
	"bimbelin/internal/modules/penilaian"
	"bimbelin/internal/modules/pertemuan"
	"bimbelin/internal/modules/siswa"
	"bimbelin/internal/modules/tagihan"
	"bimbelin/internal/modules/tutoring"
	"bimbelin/internal/modules/users"
	"bimbelin/internal/platform/config"
	"bimbelin/internal/platform/database/sqlc"
	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
	"bimbelin/internal/platform/middleware/cors"
	"bimbelin/internal/platform/middleware/logger"
	"bimbelin/internal/platform/middleware/ratelimit"
	"bimbelin/internal/platform/middleware/recovery"
	"bimbelin/internal/platform/middleware/requestid"
	"bimbelin/internal/sources/ai"
	"bimbelin/internal/sources/mailer"
	"bimbelin/internal/sources/oauth"
	"bimbelin/internal/sources/storage"
)

func New(db *pgxpool.Pool, rdb *redis.Client, cfg config.Config, email *mailer.Resend) http.Handler {
	q := sqlc.New(db)

	auth.SetCookieSecure(cfg.Auth.CookieSecure)
	tokens := auth.NewToken(cfg.Auth)
	r2 := storage.NewR2(cfg.Cloudflare)
	l := newLimits(ratelimit.New(rdb), ratelimit.PerIP(cfg.Server.TrustedProxies))

	aktivitasSvc := aktivitas.NewService(aktivitas.NewRepository(q))
	userSvc := users.NewService(users.NewRepository(db, q, r2), email, aktivitasSvc)
	akunSvc := akun.NewService(akun.NewRepository(db, q), tokens, userSvc, oauth.NewGoogle(cfg.Google), l.password, email, aktivitasSvc)
	masterSvc := master.NewService(master.NewRepository(db, q), aktivitasSvc)
	siswaSvc := siswa.NewService(siswa.NewRepository(db, q), aktivitasSvc)
	tutoringSvc := tutoring.NewService(tutoring.NewRepository(db, q), aktivitasSvc)
	pertemuanSvc := pertemuan.NewService(pertemuan.NewRepository(db, q), r2, email, aktivitasSvc)
	penilaianSvc := penilaian.NewService(penilaian.NewRepository(db, q), aktivitasSvc)
	tagihanSvc := tagihan.NewService(tagihan.NewRepository(db, q), aktivitasSvc)
	honorSvc := honor.NewService(honor.NewRepository(db, q, r2), email, aktivitasSvc)
	laporanSvc := laporan.NewService(laporan.NewRepository(db, q), ai.NewGemini(cfg.AI), aktivitasSvc)
	dashboardSvc := dashboard.NewService(dashboard.NewRepository(q))
	healthSvc := health.NewService(health.NewRepository(db))

	g := newGuards(auth.New(tokens, userSvc))

	mux := http.NewServeMux()
	mux.HandleFunc("/", notFound)

	akunRoutes(mux, g, l, akun.NewHandler(akunSvc))
	userRoutes(mux, g, users.NewHandler(userSvc))
	masterRoutes(mux, g, master.NewHandler(masterSvc))
	siswaRoutes(mux, g, siswa.NewHandler(siswaSvc))
	tutoringRoutes(mux, g, tutoring.NewHandler(tutoringSvc))
	pertemuanRoutes(mux, g, pertemuan.NewHandler(pertemuanSvc))
	penilaianRoutes(mux, g, penilaian.NewHandler(penilaianSvc))
	tagihanRoutes(mux, g, tagihan.NewHandler(tagihanSvc))
	honorRoutes(mux, g, honor.NewHandler(honorSvc))
	laporanRoutes(mux, g, l, laporan.NewHandler(laporanSvc))
	dashboardRoutes(mux, g, dashboard.NewHandler(dashboardSvc))
	aktivitasRoutes(mux, g, aktivitas.NewHandler(aktivitasSvc))

	var handler http.Handler = mux
	handler = l.global(handler)
	handler = recovery.New(handler)
	handler = cors.New(cfg.Server.AllowedOrigins)(handler)
	handler = logger.New(handler)
	handler = requestid.New(handler)

	root := http.NewServeMux()
	healthRoutes(root, l, health.NewHandler(healthSvc))
	root.Handle("/", handler)

	return root
}

func notFound(w http.ResponseWriter, r *http.Request) {
	httpx.WriteError(w, r, httpx.NotFound("endpoint tidak ditemukan", nil))
}
