package accounts

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Leave signs suspended people out on the way to a page for guests. Otherwise
// they would be sent to a page that refuses them, and could not sign in as
// somebody else.
type Leave struct{}

func (Leave) Handle(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user != nil && user.SuspendedAt != nil {
		if err := auth.Logout(r); err != nil {
			return web.Fail(err)
		}
	}

	return next(r)
}
