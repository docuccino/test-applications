// Package sessions signs people in, with a cookie or with a token.
package sessions

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

// Store starts a session. Laravel answers people who use a second factor.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[login]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.AttemptThrottled(r, form.Email, form.Password, form.Remember, rate.PerMinute(3)); err != nil {
		return web.Fail(err)
	}

	return signedIn(r)
}

// signedIn describes who signed in, and throws out suspended accounts again.
func signedIn(r *web.Request) *web.Response {
	user := auth.User[models.User](r)
	if user.SuspendedAt == nil {
		return web.JSON(user)
	}
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.Abortf(http.StatusForbidden, "Your account has been suspended.")
}

// StoreInBrowser signs in with the form of the login page, and goes on to the
// page that asked for it. Laravel sends people who use a second factor to that.
func StoreInBrowser(r *web.Request) *web.Response {
	if res := Store(r); res.Cause() != nil || res.Status != http.StatusOK {
		return res
	}

	return auth.RedirectIntendedRoute("home")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

type code struct {
	Code string `json:"code"`
}

// Challenge finishes a login with the second factor, or with a recovery code.
func Challenge(r *web.Request) *web.Response {
	in, err := r.Bind[code]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.CompleteTwoFactorChallenge(r, in.Code); err != nil {
		return web.Fail(err)
	}

	return signedIn(r)
}

// Confirm asks for the password again before something that matters.
func Confirm(r *web.Request) *web.Response {
	in, err := r.JSON[struct {
		Password string `json:"password"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.ConfirmPassword(r, in.Password); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Card shows the support card, only shortly after confirming the password.
func Card(r *web.Request) *web.Response {
	user := r.User[models.User]()

	return web.JSON(map[string]any{
		"holder": user.Name,
		"number": "C-" + user.AuthIdentifier(),
	}).WithStatus(http.StatusOK)
}
