package accounts

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/policies"
)

// Billing lets only the people who handle money past.
type Billing struct{}

func (Billing) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, policies.ManageInvoices()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
