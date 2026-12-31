package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// DeleteAttachment allows whoever may change what the file hangs on. The route
// asks for tickets:write, so an article needs its own scope here.
func DeleteAttachment(attachment *models.Attachment) auth.Ability[models.User] {
	switch owner := attachment.Attachable.(type) {
	case *models.Ticket:
		return UpdateTicket(owner)
	case *models.Comment:
		return UpdateComment(owner)
	case *models.Article:
		return func(ctx context.Context, user *models.User) error {
			if !auth.TokenCan(ctx, "articles:write") {
				return auth.Deny("Invalid scope provided.")
			}

			return models.UpdateArticle(owner)(ctx, user)
		}
	}

	return func(context.Context, *models.User) error { return auth.Allow(false) }
}
