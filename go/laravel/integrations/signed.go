package integrations

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/services"
	"app/signature"
)

// maxSigned is more than any payment event needs.
const maxSigned = 16 << 10

// RequireSignature accepts only events that the payment provider signed.
type RequireSignature struct{}

func (RequireSignature) Handle(r *web.Request, next web.Next) *web.Response {
	body, err := r.PeekBody(maxSigned + 1)
	if err != nil {
		return web.Fail(err)
	}
	if len(body) > maxSigned {
		return web.Abort(http.StatusRequestEntityTooLarge)
	}
	if !signature.Valid(services.From(r).PaymentsSecret, r.Header.Get("X-Payment-Signature"), date.Now(r), body) {
		return web.Abortf(http.StatusUnauthorized, "The signature does not match.")
	}

	return next(r)
}
