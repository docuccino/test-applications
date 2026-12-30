package tickets

import (
	"net/http"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	querybuilder "github.com/spatie/laravel-query-builder-go"

	"app/accounts"
	"app/models"
	"app/policies"
	"app/ticketing"
)

type StoreTicket struct {
	CustomerID uuid.UUID       `json:"customer_id"`
	TeamID     *int64          `json:"team_id"`
	Subject    string          `json:"subject"`
	Body       string          `json:"body"`
	Priority   models.Priority `json:"priority"`
	Channel    models.Channel  `json:"channel"`
	DueOn      *date.Date      `json:"due_on"`
	TagIDs     []int64         `json:"tag_ids"`
	Contact    *Contact        `json:"contact"`
}

func (f *StoreTicket) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomerID, rule.Required, model.Exists[models.Customer]().Where("deleted_at", nil)).Label("customer"),
		rule.Field(&f.TeamID, model.Exists[models.Team]()),
		rule.Field(&f.Subject, rule.Required, rule.Min(5), rule.Max(150)),
		rule.Field(&f.Body, rule.Required, rule.Max(10000)),
		rule.Field(&f.Priority, rule.Required, rule.In(
			models.PriorityLow, models.PriorityNormal, models.PriorityHigh, models.PriorityUrgent)),
		rule.Field(&f.Channel, rule.Required, rule.In(models.ChannelEmail, models.ChannelPhone, models.ChannelWeb)),
		rule.Field(&f.DueOn, rule.TodayOrAfter),
		rule.Field(&f.TagIDs, rule.Max(10), rule.Each(model.Exists[models.Tag]())),
		rule.Field(&f.Contact, rule.When(f.Channel == models.ChannelPhone, rule.Required)),
	)
}

// Contact is who to call back about a ticket.
type Contact struct {
	Name  string  `json:"name"`
	Phone string  `json:"phone"`
	Email *string `json:"email"`
}

func (c *Contact) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Name, rule.Required, rule.Max(100)),
		rule.Field(&c.Phone, rule.Required, rule.Regex(`^\+?[0-9 ]{6,20}$`)),
		rule.Field(&c.Email, rule.Email),
	)
}

type UpdateTicket struct {
	Subject  validation.Sometimes[string]          `json:"subject"`
	Body     validation.Sometimes[string]          `json:"body"`
	Priority validation.Sometimes[models.Priority] `json:"priority"`
	TeamID   validation.Sometimes[*int64]          `json:"team_id"`
	DueOn    validation.Sometimes[*date.Date]      `json:"due_on"`
}

func (f *UpdateTicket) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Subject, rule.Required, rule.Min(5), rule.Max(150)),
		rule.Field(&f.Body, rule.Required, rule.Max(10000)),
		rule.Field(&f.Priority, rule.Required, rule.In(
			models.PriorityLow, models.PriorityNormal, models.PriorityHigh, models.PriorityUrgent)),
		rule.Field(&f.TeamID, model.Exists[models.Team]()),
		rule.Field(&f.DueOn, rule.TodayOrAfter),
	)
}

// Index lists the tickets, the most urgent first.
//
// Deleted tickets are left out, unless `filter[trashed]` asks for them.
func Index(r *web.Request) *web.Response {
	input, err := querybuilder.FromRequest(r.Request)
	if err != nil {
		return web.Fail(err)
	}

	tickets, err := querybuilder.For(model.Query[models.Ticket](), input).
		Config(querybuilder.From(r)).
		AllowedFilters(filters()...).
		AllowedSorts(sorts...).
		AllowedIncludes(includes(r)...).
		DefaultSorts(defaultSorts...).
		Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(tickets.WithQueryString())
}

// Show finds one ticket, with the conversation about it.
func Show(r *web.Request) *web.Response {
	ticket, err := model.Query[models.Ticket]().
		Scope(models.CurrentTickets).
		With(accounts.Readable(r, "customer", "assignee", "team", "tags", "rating", "comments.user", "attachments")...).
		WithCount("comments").
		FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(ticket)
}

// Store opens a ticket for a customer.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTicket]()
	if err != nil {
		return web.Fail(err)
	}

	ticket := models.Ticket{
		CustomerID: form.CustomerID,
		TeamID:     form.TeamID,
		Subject:    form.Subject,
		Body:       form.Body,
		Priority:   form.Priority,
		Channel:    form.Channel,
		DueOn:      form.DueOn,
	}
	if err := ticketing.Open(r, &ticket, form.TagIDs); err != nil {
		return web.Fail(err)
	}

	return web.Created(ticket)
}

func Update(r *web.Request) *web.Response {
	ticket, err := current(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateTicket(&ticket)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateTicket]()
	if err != nil {
		return web.Fail(err)
	}

	if ticket.IsFinished() {
		return web.Abortf(http.StatusLocked, "%s is finished. Open it again to change it.", ticket.Reference)
	}

	if err := model.Update(r, &ticket, db.Values{
		"subject":  form.Subject,
		"body":     form.Body,
		"priority": form.Priority,
		"team_id":  form.TeamID,
		"due_on":   form.DueOn,
	}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(ticket)
}

// Destroy hides a ticket. It can be restored.
func Destroy(r *web.Request) *web.Response {
	ticket, err := current(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteTicket(&ticket)); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &ticket, db.Values{"deleted_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Restore brings a deleted ticket back.
func Restore(r *web.Request) *web.Response {
	ticket, err := model.Query[models.Ticket]().WhereNotNull("deleted_at").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteTicket(&ticket)); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &ticket, db.Values{"deleted_at": nil}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(ticket)
}

// ByReference sends the caller on to the ticket with a reference.
func ByReference(r *web.Request) *web.Response {
	ticket, err := model.Query[models.Ticket]().
		Scope(models.CurrentTickets).
		FromRouteBy(r, "reference", "reference")
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tickets.show", &ticket).WithStatus(http.StatusSeeOther)
}

func current(r *web.Request) (models.Ticket, error) {
	return model.Query[models.Ticket]().Scope(models.CurrentTickets).FromRoute(r)
}
