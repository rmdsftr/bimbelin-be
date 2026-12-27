package router

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"bimbelin/internal/platform/middleware/auth"
	"bimbelin/internal/platform/middleware/ratelimit"
)

const maxLoginBody = 8 << 10

var (
	globalRule     = ratelimit.Rule{Name: "global", Limit: 600, Window: time.Minute}
	loginRule      = ratelimit.Rule{Name: "login", Limit: 100, Window: 15 * time.Minute}
	loginEmailRule = ratelimit.Rule{Name: "login_email", Limit: 10, Window: 15 * time.Minute}
	passwordRule   = ratelimit.Rule{Name: "password", Limit: 5, Window: 15 * time.Minute}
	narasiRule     = ratelimit.Rule{Name: "narasi", Limit: 5, Window: time.Minute}
)

type routeLimit func(http.HandlerFunc) http.HandlerFunc

type limits struct {
	global     middleware
	login      routeLimit
	loginEmail routeLimit
	password   *ratelimit.Quota
	narasi     routeLimit
}

func newLimits(limiter *ratelimit.Limiter, perIP ratelimit.KeyFunc) limits {
	return limits{
		global:     limiter.Limit(globalRule, perIP),
		login:      newRouteLimit(limiter.Limit(loginRule, perIP)),
		loginEmail: newRouteLimit(limiter.Limit(loginEmailRule, perIPAndEmail(perIP))),
		password:   limiter.Quota(passwordRule),
		narasi:     newRouteLimit(limiter.Limit(narasiRule, perUser)),
	}
}

func newRouteLimit(mw middleware) routeLimit {
	return func(h http.HandlerFunc) http.HandlerFunc {
		return mw(h).ServeHTTP
	}
}

func perUser(r *http.Request) string {
	p, _ := auth.FromContext(r.Context())
	return p.UserID
}

func perIPAndEmail(perIP ratelimit.KeyFunc) ratelimit.KeyFunc {
	return func(r *http.Request) string {
		return perIP(r) + ":" + loginEmail(r)
	}
}

func loginEmail(r *http.Request) string {
	original := r.Body
	body, _ := io.ReadAll(io.LimitReader(original, maxLoginBody))
	r.Body = struct {
		io.Reader
		io.Closer
	}{io.MultiReader(bytes.NewReader(body), original), original}

	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(bytes.NewReader(body)).Decode(&req); err != nil {
		return ""
	}
	addr, err := mail.ParseAddress(strings.TrimSpace(req.Email))
	if err != nil {
		return ""
	}
	return strings.ToLower(addr.Address)
}
