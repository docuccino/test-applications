// Package verifications checks that people own the address they gave.
package verifications

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Notice tells whether the address still has to be verified.
func Notice(r *web.Request) *web.Response {
	user := r.User[models.User]()

	return web.JSON(map[string]any{"email": user.Email, "verified": user.HasVerifiedEmail()})
}

// Store sends the link again.
func Store(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.HasVerifiedEmail() {
		return web.NoContent()
	}
	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "A new link is on its way."}).WithStatus(http.StatusAccepted)
}

// Show is where the link in the mail leads.
func Show(r *web.Request) *web.Response {
	user, err := auth.VerifyEmail[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"email": user.Email, "verified": user.HasVerifiedEmail()})
}
