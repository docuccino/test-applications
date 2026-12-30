package integrations

import (
	"crypto/subtle"
	"net/http"

	"go.laravel.com/web"

	"app/services"
)

// RequirePartner lets a partner in on its own domain, with its own key.
type RequirePartner struct{}

func (RequirePartner) Handle(r *web.Request, next web.Next) *web.Response {
	expected := services.From(r).PartnerKeys[r.PathValue("partner")]
	given := r.Header.Get("X-Partner-Key")
	if expected == "" || subtle.ConstantTimeCompare([]byte(given), []byte(expected)) != 1 {
		return web.Abortf(http.StatusUnauthorized, "Send your key in the X-Partner-Key header.")
	}

	return next(r)
}
