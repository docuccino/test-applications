// Package passwords helps people who forgot theirs.
package passwords

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
)

// Forgot sends a link. It answers the same whether the address has an account
// or not, so nobody can find out which addresses do.
func Forgot(r *web.Request) *web.Response {
	var in struct {
		Email string `json:"email" transform:"lowercase"`
	}
	if err := r.ValidateInto(&in, rule.Field(&in.Email, rule.Required, rule.Email)); err != nil {
		return web.Fail(err)
	}
	// Nobody waits for the mail. How long it takes, or that it fails, would tell
	// that there is an account.
	r.Background(func(ctx context.Context) error {
		return auth.SendResetLink[models.User](r.WithContext(ctx), in.Email)
	})

	return web.JSON(map[string]string{
		"message": "If that address has an account, a link is on its way.",
	}).WithStatus(http.StatusAccepted)
}

// Check tells the page behind the link whether the link still works.
func Check(r *web.Request) *web.Response {
	user, err := auth.ValidateResetToken[models.User](r, r.URL.Query().Get("email"), r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Abortf(http.StatusGone, "This link has expired or was used before.")
	}

	return web.JSON(map[string]string{"email": user.Email}).
		WithHeader("Cache-Control", "no-store").
		WithHeader("Referrer-Policy", "no-referrer")
}

type newPassword struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *newPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password, accounts.NoZeroByte, rule.Confirmed),
	)
}

// Reset also ends every token, because one of them may be stolen.
func Reset(r *web.Request) *web.Response {
	form, err := r.Validate[newPassword]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := auth.RevokeAllTokens(r, user); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
