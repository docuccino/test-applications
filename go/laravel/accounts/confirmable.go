package accounts

import (
	"net/http"

	"go.laravel.com/web"
)

// Confirmable goes before auth.RequirePassword on a route that takes tokens too.
// Confirming the password is something that a session remembers, so a token
// cannot do it.
type Confirmable struct{}

func (Confirmable) Handle(r *web.Request, next web.Next) *web.Response {
	if !r.HasSession() {
		return web.Abortf(http.StatusLocked, "Confirm your password in a session first. A token cannot do that.")
	}

	return next(r)
}
