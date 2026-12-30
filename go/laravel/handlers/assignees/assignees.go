package assignees

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/ticketing"
)

type AssignTicket struct {
	UserID int64 `json:"user_id"`
}

func (AssignTicket) Authorize(r *web.Request) error {
	ticket, err := models.Tickets().FromRoute(r)
	if err != nil {
		return err
	}

	return auth.Authorize(r, policies.UpdateTicket(&ticket))
}

func (f *AssignTicket) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.UserID, rule.Required, model.Exists[models.User]().WhereGroup(models.Staff)))
}

// Update gives a ticket to somebody who works here.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[AssignTicket]()
	if err != nil {
		return web.Fail(err)
	}

	ticket, err := models.Tickets().FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	agent, err := model.Find[models.User](r, form.UserID)
	if err != nil {
		return web.Fail(err)
	}

	err = ticketing.Assign(r, &ticket, &agent)
	if errors.Is(err, ticketing.ErrSuspended) {
		return web.Abortf(http.StatusConflict, "%s can't take on tickets right now.", agent.Name)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(agent).WithHeader("X-Ticket", ticket.Reference)
}

// Destroy puts a ticket back in the queue.
func Destroy(r *web.Request) *web.Response {
	ticket, err := models.Tickets().FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateTicket(&ticket)); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &ticket, db.Values{"assignee_id": nil}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
