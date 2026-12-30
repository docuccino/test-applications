package accounts

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Users is how Laravel finds and saves accounts.
type Users struct{ auth.ModelUsers[models.User] }

// MarkEmailAsVerified is for the address that the link was sent to.
func (Users) MarkEmailAsVerified(ctx context.Context, user *models.User) error {
	return IfUnchanged(ctx, user, func(ctx context.Context) error {
		return model.Update(ctx, user, db.Values{"email_verified_at": date.Now(ctx)})
	})
}

// IfUnchanged writes for somebody whose account was looked at before, unless its
// password, address or second factor changed since, or it was suspended or lost
// the right to administer. When two requests at once
// change an account, one of them wins, and the other hears of it. A token that is
// made while the password changes would otherwise outlive the old password.
func IfUnchanged(ctx context.Context, user *models.User, write func(ctx context.Context) error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		now, err := model.Query[models.User]().LockForUpdate().Find(ctx, user.ID)
		if err != nil {
			return err
		}
		if now.Password != user.Password || now.Email != user.Email || !sameSecondFactor(now, *user) ||
			now.Admin != user.Admin || (now.SuspendedAt == nil) != (user.SuspendedAt == nil) {
			return web.Errorf(http.StatusConflict, "Your account changed a moment ago. Try again.")
		}

		return write(ctx)
	})
}

// sameSecondFactor does not mind that a code was used since.
func sameSecondFactor(a, b models.User) bool {
	x, y := a.TwoFactorCredentials(), b.TwoFactorCredentials()
	if x == nil || y == nil {
		return x == y
	}

	return x.EnabledAt().Equal(y.EnabledAt())
}
