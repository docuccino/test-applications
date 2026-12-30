// Package preferences keeps what a customer chose in cookies.
package preferences

import (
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
	in := struct {
		Language string `json:"language"`
		Contrast string `json:"contrast"`
	}{Contrast: "normal"}
	if err := r.ValidateInto(&in,
		rule.Field(&in.Language, rule.Required, rule.In("en", "nl")),
		rule.Field(&in.Contrast, rule.In("normal", "high")),
	); err != nil {
		return web.Fail(err)
	}

	session := &http.Cookie{Name: contrastCookie, Value: in.Contrast, Path: "/api", SameSite: http.SameSiteStrictMode}

	return web.JSON(in).
		WithCookie(cookie.New(languageCookie, in.Language, 365*24*time.Hour)).
		WithCookie(session)
}

func Destroy(*web.Request) *web.Response {
	return web.NoContent().WithoutCookie(languageCookie).WithoutCookie(contrastCookie)
}
