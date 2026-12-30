// Package resolutions resolves many tickets in one request.
package resolutions

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/ticketing"
)

// An Outcome is what became of one ticket.
type Outcome struct {
	TicketID int64   `json:"ticket_id"`
	Status   int     `json:"status"`
	Message  *string `json:"message"`
}

// Store tries each ticket by itself, so one that cannot be resolved does not
// stop the others. The answer is a 207 with the status of each.
func Store(r *web.Request) *web.Response {
	var in struct {
		TicketIDs []int64 `json:"ticket_ids"`
	}
	if err := r.ValidateInto(&in, rule.Field(&in.TicketIDs, rule.Required, rule.Max(50), rule.Each(rule.Distinct))); err != nil {
		return web.Fail(err)
	}

	outcomes := make([]Outcome, len(in.TicketIDs))
	for i, id := range in.TicketIDs {
		outcomes[i] = Outcome{TicketID: id, Status: http.StatusOK}
		if err := resolve(r, id); err != nil {
			message := web.PublicMessage(r, err)
			outcomes[i].Status, outcomes[i].Message = web.StatusOf(err), &message
		}
	}

	return web.JSON(outcomes).WithStatus(http.StatusMultiStatus)
}

func resolve(ctx context.Context, id int64) error {
	ticket, err := model.Query[models.Ticket]().Scope(models.CurrentTickets).WhereEq("id", id).First(ctx)
	if err != nil {
		return err
	}
	if err := auth.Authorize(ctx, policies.UpdateTicket(&ticket)); err != nil {
		return err
	}

	return ticketing.Move(ctx, &ticket, models.TicketResolved)
}
