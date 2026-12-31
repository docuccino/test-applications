// Package versions holds what the versions of the API share and differ in.
package versions

import (
	"bytes"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/lang"
	"go.laravel.com/web"
)

// Deprecated marks the answers of an old version, and points at the new one.
type Deprecated struct {
	Since, Sunset time.Time
	Successor     string
}

func (m Deprecated) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	res.Header.Set("Deprecation", "@"+strconv.FormatInt(m.Since.Unix(), 10))
	res.Header.Set("Sunset", m.Sunset.UTC().Format(http.TimeFormat))
	res.Header.Add("Link", "<"+m.Successor+`>; rel="successor-version"`)

	return res
}

// Localized answers in the language the client prefers.
func Localized(r *web.Request, next web.Next) *web.Response {
	locale := r.PreferredLocale()
	res := next(r.WithContext(lang.WithLocale(r, locale)))
	res.Header.Set("Content-Language", locale)

	return res
}

// AcceptOnly refuses clients that cannot read any of the media types.
func AcceptOnly(types ...string) web.MiddlewareFunc {
	return func(r *web.Request, next web.Next) *web.Response {
		if !r.Accepts(types...) {
			return web.JSON(map[string]any{
				"message":   lang.Get(r, "None of the accepted media types is available."),
				"available": types,
			}).WithStatus(http.StatusNotAcceptable)
		}

		return next(r)
	}
}

type revision struct{ date string }

func (v *revision) Handle(r *web.Request, next web.Next) *web.Response {
	asked := r.Header.Get("Helpdesk-Version")
	switch {
	case asked == "":
		asked = v.date
	case !slices.Contains(Known, asked):
		return web.Abortf(http.StatusBadRequest, "%s", lang.Get(r, "The version \":version\" does not exist.", "version", strings.ToValidUTF8(asked, "\uFFFD")))
	}

	return next(r).WithHeader("Helpdesk-Version", asked)
}

// Known lists the revisions of the second version that clients can ask for.
var Known = []string{"2026-06-01", Latest}

// Latest is the revision for clients that name none.
const Latest = "2026-11-01"

// Pinned lets a client name the revision it was written for.
func Pinned(latest string) web.Middleware { return &revision{latest} }

// Enveloped puts the JSON of each good answer under a data key.
func Enveloped(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res.Status >= 300 || len(res.Body) == 0 || !strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") {
		return res
	}

	body, err := json.Marshal(struct {
		Data json.RawMessage `json:"data"`
		Meta map[string]any  `json:"meta"`
	}{bytes.TrimSpace(res.Body), map[string]any{"partner": r.PathValue("partner")}})
	if err != nil {
		return web.Fail(err)
	}
	res.Body = body

	return res
}
