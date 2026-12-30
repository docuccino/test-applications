package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// Administer allows the people who run the helpdesk itself.
func Administer() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Admin)
	}
}
