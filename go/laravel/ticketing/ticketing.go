// Package ticketing holds what happens to a ticket, whoever asks for it.
package ticketing

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/models"
)

var transitions = map[models.TicketStatus][]models.TicketStatus{
	models.TicketOpen:     {models.TicketPending, models.TicketResolved, models.TicketClosed},
	models.TicketPending:  {models.TicketOpen, models.TicketResolved},
	models.TicketResolved: {models.TicketOpen, models.TicketClosed},
}

// Open stores a new ticket and gives it a reference.
func Open(ctx context.Context, ticket *models.Ticket, tagIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// Nobody can delete the customer from here on. See the handler that does.
		if _, err := models.Customers().LockForUpdate().Find(ctx, ticket.CustomerID); err != nil {
			return fmt.Errorf("opening a ticket: %w", err)
		}
		if err := checkQueue(ctx, ticket.TeamID); err != nil {
			return fmt.Errorf("opening a ticket: %w", err)
		}

		last, err := model.Query[models.Ticket]().Max[*int64](ctx, "id")
		if err != nil {
			return err
		}

		number := int64(1)
		if last != nil {
			number = *last + 1
		}
		ticket.Reference = models.TicketReference(number)

		if err := model.Create(ctx, ticket); err != nil {
			return err
		}
		if len(tagIDs) == 0 {
			return nil
		}

		return model.AttachTo(ctx, ticket, "tags", tagIDs...)
	})
}

// OpenFromMail stores the ticket of a mail. A mail server sends the same mail
// again when it did not hear us, so that gets the reference of the first time.
func OpenFromMail(ctx context.Context, ticket *models.Ticket, messageID string) error {
	// A deleted ticket counts too. Its mail is no new question.
	known := model.Query[models.Ticket]().WhereEq("message_id", messageID)
	ticket.MessageID = &messageID

	first, err := known.First(ctx)
	if db.IsNotFound(err) {
		if err = Open(ctx, ticket, nil); !db.IsUniqueViolation(err) {
			return err
		}
		first, err = known.First(ctx)
	}
	if err != nil {
		return err
	}
	*ticket = first

	return nil
}

// checkQueue locks the team, so that two tickets at once cannot take the last place.
func checkQueue(ctx context.Context, teamID *int64) error {
	if teamID == nil {
		return nil
	}

	team, err := model.Query[models.Team]().LockForUpdate().Find(ctx, *teamID)
	if err != nil {
		return err
	}
	if team.Settings.V.MaxOpen == 0 {
		return nil
	}

	open, err := model.Related[models.Ticket](&team).WhereEq("status", models.TicketOpen).Count(ctx)
	if err != nil {
		return err
	}
	if open >= team.Settings.V.MaxOpen {
		return ErrQueueFull
	}

	return nil
}

// Move changes the status of a ticket, if it may go there. The reason may be empty.
func Move(ctx context.Context, ticket *models.Ticket, to models.TicketStatus, reason string) error {
	if !slices.Contains(transitions[ticket.Status], to) {
		return &TransitionError{From: ticket.Status, To: to}
	}

	values := db.Values{"status": to, "status_reason": nil}
	if reason != "" {
		values["status_reason"] = reason
	}
	switch to {
	case models.TicketResolved:
		values["resolved_at"] = date.Now(ctx)
	case models.TicketOpen:
		values["resolved_at"] = nil
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		now, err := models.Tickets().LockForUpdate().Find(ctx, ticket.ID)
		if err != nil {
			return err
		}
		if now.Status != ticket.Status {
			// Another request moved it meanwhile.
			return &TransitionError{From: now.Status, To: to}
		}

		if to == models.TicketOpen {
			if err := checkQueue(ctx, now.TeamID); err != nil {
				return err
			}
		}

		return model.Update(ctx, ticket, values)
	})
}

// Change stores other values of a ticket. An open one needs a place in the team
// that it goes to.
func Change(ctx context.Context, ticket *models.Ticket, team validation.Sometimes[*int64], values db.Values) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		now, err := models.Tickets().LockForUpdate().Find(ctx, ticket.ID)
		if err != nil {
			return err
		}
		if team.Present {
			values["team_id"] = team.Value
			stays := now.TeamID != nil && team.Value != nil && *now.TeamID == *team.Value
			if now.Status == models.TicketOpen && !stays {
				if err := checkQueue(ctx, team.Value); err != nil {
					return err
				}
			}
		}

		return model.Update(ctx, ticket, values)
	})
}

// Restore brings a deleted ticket back. An open one needs a place again.
func Restore(ctx context.Context, ticket *models.Ticket) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if ticket.Status == models.TicketOpen {
			if err := checkQueue(ctx, ticket.TeamID); err != nil {
				return err
			}
		}

		return model.Update(ctx, ticket, db.Values{"deleted_at": nil})
	})
}

// Assign gives the ticket to an agent.
func Assign(ctx context.Context, ticket *models.Ticket, agent *models.User) error {
	if agent.SuspendedAt != nil {
		return ErrSuspended
	}

	return model.Update(ctx, ticket, db.Values{"assignee_id": agent.ID})
}
