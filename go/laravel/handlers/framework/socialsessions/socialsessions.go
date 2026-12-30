// Package socialsessions signs customers in with an account they have elsewhere.
package socialsessions

import (
	"cmp"
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Redirect(r *web.Request) *web.Response {
	return social.Redirect(r, social.Provider(r.PathValue("provider")))
}

// Callback signs in whoever comes back from the provider, and signs new people up.
func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.Provider(r.PathValue("provider")))
	if err != nil {
		return web.Fail(err)
	}
	user, err := find(r, profile)
	if err != nil {
		return web.Fail(err)
	}
	if user.SuspendedAt != nil {
		return web.Abortf(http.StatusForbidden, "Your account has been suspended.")
	}
	if err := auth.LoginWithTwoFactor(r, user, false); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}

// find never links an account by its address alone. Whoever owns the account
// has to sign in with the password that belongs to it.
func find(ctx context.Context, profile *social.Profile) (*models.User, error) {
	user, err := model.Query[models.User]().
		WhereEq("provider", profile.Provider).
		WhereEq("provider_id", profile.ID).
		First(ctx)
	if !db.IsNotFound(err) {
		return &user, err
	}

	email := profile.VerifiedEmail()
	if email == "" {
		return nil, web.Errorf(http.StatusForbidden, "The provider has not confirmed your email address.")
	}
	user = models.User{
		Name:            cmp.Or(profile.Name, email),
		Email:           email,
		EmailVerifiedAt: new(date.Now(ctx)),
		Role:            models.RoleCustomer,
		Provider:        &profile.Provider,
		ProviderID:      &profile.ID,
	}
	err = model.Create(ctx, &user)
	if db.IsUniqueViolation(err) {
		return nil, web.Errorf(http.StatusConflict, "This address has an account already. Sign in with its password.")
	}

	return &user, err
}
