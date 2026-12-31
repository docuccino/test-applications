// Package accounts looks after the people who work at the helpdesk.
package accounts

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

// Active turns away users whose account is suspended.
type Active struct{}

func (Active) Handle(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user != nil && user.SuspendedAt != nil {
		return web.Abortf(http.StatusForbidden, "Your account has been suspended.")
	}
	if res := notText(r); res != nil {
		return res
	}

	return next(r)
}
