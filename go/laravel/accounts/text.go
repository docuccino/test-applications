package accounts

import (
	"mime"
	"net/http"
	"unicode/utf8"

	"go.laravel.com/web"
)

// notText refuses a form with a value that is not UTF-8. It could be stored, and
// then no answer in JSON could hold it. Laravel refuses such a body in JSON
// itself. This reads the form, so it comes after the guard. The names of files
// are not among the values: see files.Named.
func notText(r *web.Request) *web.Response {
	kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if kind != "application/x-www-form-urlencoded" && kind != "multipart/form-data" {
		return nil
	}

	valid := true
	r.Transform(func(key string, value any) any {
		valid = valid && utf8.ValidString(key)
		if text, ok := value.(string); ok {
			valid = valid && utf8.ValidString(text)
		}

		return value
	})
	// Laravel answers what else is wrong with the body, after the other guards.
	if err := r.ParseInput(); err == nil && !valid {
		return web.Abortf(http.StatusBadRequest, "The form is not valid UTF-8.")
	}

	return nil
}
