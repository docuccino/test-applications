package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func OrderParts() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role == models.RoleTechnician)
	}
}
