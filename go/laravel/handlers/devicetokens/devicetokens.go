package devicetokens

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
)

const lifetime = 30 * 24 * time.Hour

// Store gives a device a token. A device of somebody with a second factor
// first hears that it has to ask for the code.
//
// Without scopes the token may only read devices, and with an empty list it may
// do nothing. The answer says what it may do.
func Store(r *web.Request) *web.Response {
	var in struct {
		Email      string   `json:"email" transform:"lowercase"`
		Password   string   `json:"password"`
		Code       string   `json:"code"`
		DeviceName string   `json:"device_name"`
		Scopes     []string `json:"scopes"`
	}
	if err := r.ValidateInto(&in,
		rule.Field(&in.Email, rule.Required, rule.Email),
		rule.Field(&in.Password, rule.Required),
		rule.Field(&in.DeviceName, rule.Required, rule.Max(40)),
		rule.Field(&in.Scopes, rule.Each(rule.In("account", "bookings", "devices:read", "devices:write", "loans", "questions"))),
	); err != nil {
		return web.Fail(err)
	}

	if in.Scopes == nil {
		in.Scopes = []string{"devices:read"}
	}

	user, err := auth.Validate[models.User](r, in.Email, in.Password)
	switch {
	case err != nil:
		return web.Fail(err)
	case user == nil:
		return web.Invalid("email", "These credentials do not match our records.")
	case user.SuspendedAt != nil:
		return web.Abortf(http.StatusForbidden, "Your account has been suspended.")
	case auth.HasTwoFactor(user) && in.Code == "":
		return web.JSON(map[string]bool{"two_factor": true})
	case auth.HasTwoFactor(user):
		if _, err := auth.VerifyTwoFactor(r, user, in.Code); err != nil {
			return web.Fail(err)
		}
	}

	var token *auth.NewAccessToken
	err = accounts.IfUnchanged(r, user, func(ctx context.Context) error {
		token, err = auth.CreateToken(ctx, user, in.DeviceName, auth.WithScopes(in.Scopes...), auth.ExpiresIn(lifetime))

		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"token":      token.PlainText(),
		"expires_at": date.Now(r).Add(lifetime).UTC(),
		"scopes":     token.Token.Scopes,
	}).WithStatus(http.StatusCreated).WithHeader("Cache-Control", "no-store")
}

// Current describes the token that came with the request.
func Current(r *web.Request) *web.Response {
	token := auth.CurrentToken(r)
	if token == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.JSON(token)
}

func Destroy(r *web.Request) *web.Response {
	token := auth.CurrentToken(r)
	if token == nil {
		return web.Abort(401)
	}
	if err := token.Revoke(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
