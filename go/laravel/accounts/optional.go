package accounts

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Optional is for routes that guests may use too. Somebody who is suspended is
// a guest there, and gets nothing that only staff or customers see.
type Optional struct{}

func (Optional) Handle(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user != nil && user.SuspendedAt != nil {
		r = r.WithContext(auth.WithUser[models.User](r, nil))
	}
	if res := notText(r); res != nil {
		return res
	}

	return next(r)
}
