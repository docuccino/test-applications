// Package actions holds what the buttons in our Slack messages do.
package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/slack"

	"app/models"
	"app/ticketing"
)

// TakeTicket tells the customer's side that somebody looks at the ticket.
//
// Deliberate: anybody who can see the message in Slack can press the button. A
// real application looks up interaction.UserID and asks a policy, as it would
// for any other request.
type TakeTicket struct {
	TicketID int64 `json:"ticket_id"`
}

func (TakeTicket) ActionName() string { return "take-ticket" }

func (a TakeTicket) Handle(ctx context.Context, _ *slack.Interaction) error {
	ticket, err := model.Find[models.Ticket](ctx, a.TicketID)
	if db.IsNotFound(err) || err == nil && ticket.Status != models.TicketOpen {
		return nil
	}
	if err != nil {
		return err
	}

	return ticketing.Move(ctx, &ticket, models.TicketPending)
}

var All = []slack.Action{TakeTicket{}}
