package tokens

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
)

type StoreToken struct {
	Email     string   `json:"email" transform:"lowercase"`
	Password  string   `json:"password"`
	Device    string   `json:"device"`
	Scopes    []string `json:"scopes"`
	ExpiresIn *int     `json:"expires_in_days"`
}

func (f *StoreToken) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
		rule.Field(&f.Device, rule.Required, rule.Max(60)).Label("device name"),
		rule.Field(&f.Scopes, rule.Max(len(accounts.Scopes)), rule.Each(rule.Required, rule.Distinct, rule.In(accounts.Scopes...))),
		rule.Field(&f.ExpiresIn, rule.Between(1, 365)),
	)
}

type NewToken struct {
	Token     string                   `json:"token"`
	TokenType string                   `json:"token_type"`
	Details   auth.PersonalAccessToken `json:"details"`
	User      *models.User             `json:"user"`
}

// Store signs a device in with an email address and a password.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreToken]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Invalid("email", "These credentials do not match our records.")
	}
	if user.SuspendedAt != nil {
		return web.Abortf(http.StatusForbidden, "Your account has been suspended.")
	}

	if auth.HasTwoFactor(user) {
		return web.Abortf(http.StatusForbidden, "This account has a second factor. Ask for a token at /api/v2/tokens.")
	}

	var options []auth.TokenOption
	if len(form.Scopes) > 0 {
		options = append(options, auth.WithScopes(form.Scopes...))
	}
	if form.ExpiresIn != nil {
		options = append(options, auth.ExpiresIn(time.Duration(*form.ExpiresIn)*24*time.Hour))
	}

	var token *auth.NewAccessToken
	err = accounts.IfUnchanged(r, user, func(ctx context.Context) error {
		token, err = auth.CreateToken(ctx, user, form.Device, options...)

		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(NewToken{
		Token:     token.PlainText(),
		TokenType: "Bearer",
		Details:   token.Token,
		User:      user,
	}).WithHeader("Cache-Control", "no-store")
}

func Index(r *web.Request) *web.Response {
	tokens, err := auth.Tokens(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(tokens)
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("token")
	if err != nil {
		return web.Fail(err)
	}

	token, err := auth.FindToken(r, models.CurrentUser(r), id)
	if err != nil {
		return web.Fail(err)
	}
	if token == nil {
		return web.Abort(http.StatusNotFound)
	}

	if err := token.Revoke(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
