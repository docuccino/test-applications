package accounts

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/lang"
	"go.laravel.com/rate"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/models"
)

// How often a minute somebody may try a password for one address, and from one
// network for all addresses, or they could try one password on every address.
// Every way to sign in counts here. Laravel counts too, but apart for a session
// and for a token.
var (
	guesses        = rate.PerMinute(3)
	networkGuesses = rate.PerMinute(30)
)

// SignIn starts a session for whoever knows the password.
func SignIn(r *web.Request, email, password string, remember bool) error {
	return guess(r, email, func() (bool, error) {
		err := auth.Attempt(r, email, password, remember)

		return err == nil || errors.Is(err, auth.ErrTwoFactorRequired), err
	})
}

// Check returns the user with this password, or nil.
func Check(r *web.Request, email, password string) (*models.User, error) {
	var user *models.User
	err := guess(r, email, func() (right bool, err error) {
		user, err = auth.Validate[models.User](r, email, password)

		return user != nil, err
	})

	return user, err
}

// guess counts a try. A right password forgets those for its address, but not
// those of the network: one known password would give endless guesses.
func guess(r *web.Request, email string, try func() (right bool, err error)) error {
	network := "guesses:" + r.IPNetwork()
	key := "guesses:" + strings.ToLower(str.ASCII(email)) + "|" + r.IPNetwork()
	_, err := rate.Attempt(r, network, networkGuesses)
	if err == nil {
		_, err = rate.Attempt(r, key, guesses)
	}
	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		return tooManyGuesses(r, tooMany)
	}
	if err != nil {
		return err
	}

	right, err := try()
	if right {
		if failed := rate.Clear(r, key); failed != nil {
			return failed
		}
	}

	return err
}

// tooManyGuesses says it as Laravel does, so the login page shows it at the address.
func tooManyGuesses(r *web.Request, err *rate.TooManyAttemptsError) error {
	header := err.Header()
	seconds := header.Get("Retry-After")
	count := 2
	if seconds == "1" {
		count = 1
	}
	message := lang.Choice(r, count, "Too many login attempts. Please try again in :seconds second.",
		"Too many login attempts. Please try again in :seconds seconds.", "seconds", seconds)

	return &web.Error{Status: http.StatusTooManyRequests, Message: message, Header: header, Err: err.On("email", message)}
}
