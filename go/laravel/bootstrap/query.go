package bootstrap

import (
	"net/http"
	"net/url"
	"unicode/utf8"

	"go.laravel.com/web"
)

// wellFormedQuery refuses a query string that does not parse, such as one with
// a semicolon, or that is not UTF-8. Without it, a package that reads the query
// fails with a 500, and so does an answer in JSON that repeats a value.
func wellFormedQuery(r *web.Request, next web.Next) *web.Response {
	_, err := url.ParseQuery(r.URL.RawQuery)
	if text, _ := url.QueryUnescape(r.URL.RawQuery); err != nil || !utf8.ValidString(text) {
		return web.Abortf(http.StatusBadRequest, "The query string is malformed.")
	}

	return next(r)
}
