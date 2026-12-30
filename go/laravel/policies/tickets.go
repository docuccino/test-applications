package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// UpdateTicket allows the staff that handles a ticket. A customer has no part in
// it, wherever the request comes from: a button in Slack has no route to stop them.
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
	if !user.IsStaff() {
		return false
	}
	if user.Admin || user.Role == models.RoleSupervisor {
		return true
	}

	return ticket.AssigneeID == nil || *ticket.AssigneeID == user.ID
}
