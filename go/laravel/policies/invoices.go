package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func ManageInvoices() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.Admin || user.Role == models.RoleBilling {
			return nil
		}

		return auth.Deny("Ask the billing team for access.")
	}
}
