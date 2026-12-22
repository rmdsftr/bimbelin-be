package router

import (
	"net/http"

	"bimbelin/internal/platform/middleware/auth"
)

type middleware func(http.Handler) http.Handler

type guard func(http.HandlerFunc) http.Handler

type guards struct {
	login guard
	owner guard
	tutor guard
}

func newGuards(authMW middleware) guards {
	return guards{
		login: chain(authMW),
		owner: chain(authMW, auth.RequireRole(auth.RoleOwner)),
		tutor: chain(authMW, auth.RequireRole(auth.RoleTutor)),
	}
}

func chain(mws ...middleware) guard {
	return func(h http.HandlerFunc) http.Handler {
		var handler http.Handler = h
		for i := len(mws) - 1; i >= 0; i-- {
			handler = mws[i](handler)
		}
		return handler
	}
}
