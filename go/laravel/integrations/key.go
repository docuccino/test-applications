// Package integrations lets other systems hand work to the helpdesk.
package integrations

import (
	"crypto/subtle"
	"net/http"

	"go.laravel.com/web"

	"app/services"
)

// RequireKey accepts only requests that carry the key of an integration.
type RequireKey struct{}

func (RequireKey) Handle(r *web.Request, next web.Next) *web.Response {
	key := r.Header.Get("X-Integration-Key")
	if key == "" {
		return web.JSON(map[string]string{"error": "missing_key"}).WithStatus(http.StatusUnauthorized)
	}

	if subtle.ConstantTimeCompare([]byte(key), []byte(services.From(r).IntegrationKey)) != 1 {
		return web.JSON(map[string]string{"error": "wrong_key"}).WithStatus(http.StatusForbidden)
	}

	return next(r)
}
