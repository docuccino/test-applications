package accounts

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

// Admin hides the back office from everybody but its administrators.
type Admin struct{}

func (Admin) Handle(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user == nil || !user.Admin {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}
