package accounts

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

// Staff keeps customers, who have accounts too, out of the desk's own API.
type Staff struct{}

func (Staff) Handle(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user == nil || !user.IsStaff() {
		return web.Abortf(http.StatusForbidden, "This part of the API is for the helpdesk's staff.")
	}

	return next(r)
}
