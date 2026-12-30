package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// DeleteAttachment allows whoever may change what the file hangs on.
func DeleteAttachment(attachment *models.Attachment) auth.Ability[models.User] {
	switch owner := attachment.Attachable.(type) {
	case *models.Ticket:
		return UpdateTicket(owner)
	case *models.Comment:
		return UpdateComment(owner)
	case *models.Article:
		return models.UpdateArticle(owner)
	}

	return func(context.Context, *models.User) error { return auth.Allow(false) }
}
