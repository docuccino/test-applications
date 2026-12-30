package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func UpdateComment(comment *models.Comment) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.ID == comment.UserID)
	}
}
