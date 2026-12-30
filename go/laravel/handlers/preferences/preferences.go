// Package preferences keeps what a customer chose in cookies.
package preferences

import (
	"cmp"
	"net/http"
	"time"

	"go.laravel.com/cookie"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

const (
	languageCookie = "helpdesk_language"
	contrastCookie = "helpdesk_contrast"
)

func Show(r *web.Request) *web.Response {
	chosen, err := r.Cookie(languageCookie)
	if err != nil {
		return web.NoContent()
	}

	return web.JSON(map[string]any{
		"language": chosen.Value,
		"contrast": r.CookieValue(contrastCookie) == "high",
	})
}

func Update(r *web.Request) *web.Response {
	var in struct {
		Language string `json:"language"`
		Contrast string `json:"contrast"`
	}
	if err := r.ValidateInto(&in,
		rule.Field(&in.Language, rule.Required, rule.In("en", "nl")),
		rule.Field(&in.Contrast, rule.In("normal", "high")),
	); err != nil {
		return web.Fail(err)
	}

	in.Contrast = cmp.Or(in.Contrast, "normal")

	return web.JSON(in).
		WithCookie(cookie.New(languageCookie, in.Language, 365*24*time.Hour)).
		WithCookie(contrast(in.Contrast))
}

func Destroy(*web.Request) *web.Response {
	gone := contrast("")
	gone.MaxAge = -1

	return web.NoContent().WithoutCookie(languageCookie).WithCookie(gone)
}

// contrast is a cookie for the API only. A browser forgets it when it is told
// so with the same path.
func contrast(value string) *http.Cookie {
	return &http.Cookie{Name: contrastCookie, Value: value, Path: "/api", SameSite: http.SameSiteStrictMode}
}
