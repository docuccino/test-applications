package integrations

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/web"
)

// RequireSlack refuses every button while there is no secret to check it with.
// Laravel answers a 500 then, which anybody could cause.
type RequireSlack struct{}

func (RequireSlack) Handle(r *web.Request, next web.Next) *web.Response {
	if config.From(r).Slack.SigningSecret == "" {
		return web.Text("The request isn't signed by Slack.\n").WithStatus(http.StatusUnauthorized)
	}

	return next(r)
}
