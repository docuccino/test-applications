package problems

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/web"
)

// Envelope gives a partner its answers the way the partner's own API has them.
func Envelope(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res.Status == http.StatusNoContent {
		return web.JSON(map[string]any{"success": true})
	}
	if cause := res.Cause(); cause != nil {
		return web.JSON(map[string]any{
			"success": false,
			"reason":  web.PublicMessage(r, cause),
		}).WithStatus(res.Status)
	}

	return res.WithHeader("X-Partner", "true")
}

// Hours closes the terminals at night.
func Hours(open, closed int) web.MiddlewareFunc {
	return func(r *web.Request, next web.Next) *web.Response {
		if hour := date.Now(r).Hour(); hour < open || hour >= closed {
			return web.Abortf(http.StatusServiceUnavailable, "The terminals open at %d:00.", open).
				WithHeader("Retry-After", "3600")
		}

		return next(r)
	}
}
