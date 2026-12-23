package auth

import (
	"net/http"
	"time"

	"bimbelin/internal/platform/httpx"
)

const (
	accessCookie  = "access_token"
	refreshCookie = "refresh_token"
	accessPath    = "/"
	refreshPath   = "/auth"
)

var cookieSecure = true

func SetCookieSecure(secure bool) {
	cookieSecure = secure
}

func SetCookies(w http.ResponseWriter, pair TokenPair) {
	setCookie(w, accessCookie, pair.Access, accessPath, pair.RefreshExp)
	setCookie(w, refreshCookie, pair.Refresh, refreshPath, pair.RefreshExp)
}

func ClearCookies(w http.ResponseWriter) {
	clearAccessCookie(w)
	setCookie(w, refreshCookie, "", refreshPath, time.Time{})
}

func RefreshTokenFromCookie(r *http.Request) (string, error) {
	c, err := r.Cookie(refreshCookie)
	if err != nil || c.Value == "" {
		return "", httpx.Unauthorized("Sesi habis, silakan login kembali", err)
	}
	return c.Value, nil
}

func clearAccessCookie(w http.ResponseWriter) {
	setCookie(w, accessCookie, "", accessPath, time.Time{})
}

func setCookie(w http.ResponseWriter, name, value, path string, exp time.Time) {
	c := &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		Expires:  exp,
		HttpOnly: true,
		Secure:   cookieSecure,
		SameSite: http.SameSiteLaxMode,
	}
	if value == "" {
		c.Expires = time.Time{}
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}
