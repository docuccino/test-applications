package transitions

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/ticketing"
)

type StoreTransition struct {
	Status models.TicketStatus `json:"status"`
	Reason string              `json:"reason"`
}

func (f *StoreTransition) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(
			models.TicketOpen, models.TicketPending, models.TicketResolved, models.TicketClosed)),
		rule.Field(&f.Reason,
			rule.When(f.Status == models.TicketClosed, rule.Required, rule.Min(10)),
			rule.Max(500)),
	)
}

// Store moves a ticket to another status.
//
// A closed ticket is archived a little later, so it answers with a 202.
func Store(r *web.Request) *web.Response {
	ticket, err := model.Query[models.Ticket]().Scope(models.CurrentTickets).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateTicket(&ticket)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreTransition]()
	if err != nil {
		return web.Fail(err)
	}

	if err := ticketing.Move(r, &ticket, form.Status); err != nil {
		return web.Fail(err)
	}

	status := http.StatusOK
	switch form.Status {
	case models.TicketClosed:
		status = http.StatusAccepted
	case models.TicketResolved:
		status = http.StatusCreated
	}

	return web.JSON(ticket).WithStatus(status)
}
