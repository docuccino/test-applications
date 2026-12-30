package bootstrap

import (
	"net/http"
	"net/url"

	"go.laravel.com/web"
)

// wellFormedQuery refuses a query string that does not parse, such as one with
// a semicolon. Without it, a package that reads the query fails with a 500.
func wellFormedQuery(r *web.Request, next web.Next) *web.Response {
	if _, err := url.ParseQuery(r.URL.RawQuery); err != nil {
		return web.Abortf(http.StatusBadRequest, "The query string is malformed.")
	}

	return next(r)
}
