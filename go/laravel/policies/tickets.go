package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func UpdateTicket(ticket *models.Ticket) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(handles(user, ticket))
	}
}

func DeleteTicket(ticket *models.Ticket) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if !user.Admin && user.Role != models.RoleSupervisor {
			return auth.Deny("Only a supervisor can delete a ticket.")
		}

		return nil
	}
}

func handles(user *models.User, ticket *models.Ticket) bool {
	if user.Admin || user.Role == models.RoleSupervisor {
		return true
	}

	return ticket.AssigneeID == nil || *ticket.AssigneeID == user.ID
}
