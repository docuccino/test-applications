// Package twofactor lets people protect their account with a second factor.
package twofactor

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Store starts the setup. It counts only once Confirm has seen a code.
func Store(r *web.Request) *web.Response {
	if err := auth.EnableTwoFactor(r); err != nil {
		return web.Fail(err)
	}
	setup, err := auth.PendingTwoFactorSetup(r)
	if err != nil {
		return web.Fail(err)
	}
	if setup == nil {
		return web.Abortf(http.StatusConflict, "A second factor is on already.")
	}

	return web.JSON(map[string]string{"secret": setup.Secret(), "url": setup.OTPAuthURL()}).
		WithStatus(http.StatusCreated).
		WithHeader("Cache-Control", "no-store")
}

// Confirm turns the second factor on, and shows the recovery codes this once.
func Confirm(r *web.Request) *web.Response {
	in, err := r.Bind[struct {
		Code string `json:"code"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.ConfirmTwoFactor(r, in.Code); err != nil {
		return web.Fail(err)
	}

	return recoveryCodes(r)
}

// ReplaceRecoveryCodes makes new codes, and the old ones stop working.
func ReplaceRecoveryCodes(r *web.Request) *web.Response {
	// Laravel does nothing here, and says nothing.
	if !auth.HasTwoFactor(models.CurrentUser(r)) {
		return web.Abortf(http.StatusConflict, "Turn the second factor on first.")
	}
	if err := auth.RegenerateRecoveryCodes(r); err != nil {
		return web.Fail(err)
	}

	return recoveryCodes(r)
}

func recoveryCodes(r *web.Request) *web.Response {
	return web.JSON(map[string][]string{
		"recovery_codes": models.CurrentUser(r).TwoFactorCredentials().RecoveryCodes(),
	}).WithHeader("Cache-Control", "no-store")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.DisableTwoFactor(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
