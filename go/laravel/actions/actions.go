// Package actions holds what the buttons in our Slack messages do.
package actions

import (
	"context"
	"log/slog"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/slack"

	"app/models"
	"app/policies"
	"app/ticketing"
)

// TakeTicket tells the customer's side that somebody looks at the ticket. Many
// people can see the message in Slack, so the button asks who pressed it, and
// does nothing for people who may not change the ticket.
type TakeTicket struct {
	TicketID int64 `json:"ticket_id"`
}

func (TakeTicket) ActionName() string { return "take-ticket" }

func (a TakeTicket) Handle(ctx context.Context, interaction *slack.Interaction) error {
	ticket, err := model.Find[models.Ticket](ctx, a.TicketID)
	if db.IsNotFound(err) || err == nil && ticket.Status != models.TicketOpen {
		return nil
	}
	if err != nil {
		return err
	}

	user, err := model.Query[models.User]().WhereEq("slack_id", interaction.UserID).WhereNull("suspended_at").First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return err
	}
	if err != nil || policies.UpdateTicket(&ticket)(ctx, &user) != nil {
		slog.WarnContext(ctx, "somebody without access pressed a button in Slack", "slack_user", interaction.UserID, "ticket", ticket.ID)

		return nil
	}

	return ticketing.Move(ctx, &ticket, models.TicketPending)
}

var All = []slack.Action{TakeTicket{}}
