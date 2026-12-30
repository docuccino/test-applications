package ticketimports

import (
	"context"
	"fmt"
	"net/http"
	"unicode/utf8"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
	"app/ticketing"
)

type row struct {
	CustomerEmail string          `json:"customer_email"`
	Subject       string          `json:"subject"`
	Body          string          `json:"body"`
	Priority      models.Priority `json:"priority"`
}

type Import struct {
	ID       uuid.UUID `json:"id"`
	Imported int       `json:"imported"`
	Tickets  []string  `json:"tickets"`
}

// Store takes over tickets from another helpdesk, as a JSON array.
func Store(r *web.Request) *web.Response {
	rows, err := r.JSON[[]row]()
	if err != nil {
		return web.Fail(err)
	}
	if len(rows) == 0 || len(rows) > 100 {
		return web.Abortf(http.StatusUnprocessableEntity, "Send between 1 and 100 tickets.")
	}

	tickets, invalid, err := match(r, rows)
	if err != nil {
		return web.Fail(err)
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	result := Import{ID: uuid.NewV7(), Tickets: []string{}}
	for i := range tickets {
		if err := ticketing.Open(r, &tickets[i], nil); err != nil {
			return web.Fail(err)
		}

		result.Imported++
		result.Tickets = append(result.Tickets, tickets[i].Reference)
	}

	return responses.Accepted(result)
}

// problems says what is wrong with a row, by field. Another helpdesk may have
// been less strict, so a subject can be short, and a body can be missing. A row
// without a priority gets the lowest.
func (r row) problems() map[string]string {
	problems := map[string]string{}
	if length := utf8.RuneCountInString(r.Subject); length < 1 || length > 150 {
		problems["subject"] = "The subject must have between 1 and 150 characters."
	}
	if utf8.RuneCountInString(r.Body) > 10_000 {
		problems["body"] = "The body must not have more than 10000 characters."
	}
	if r.Priority < 0 || r.Priority > models.PriorityUrgent {
		problems["priority"] = "The priority must be between 1 and 4."
	}

	return problems
}

// match finds the customer behind each row, and notes what is wrong with the rows.
func match(ctx context.Context, rows []row) ([]models.Ticket, validation.Errors, error) {
	var tickets []models.Ticket
	var invalid validation.Errors
	for i, row := range rows {
		for field, message := range row.problems() {
			invalid.Add(fmt.Sprintf("%d.%s", i, field), message)
		}
		customer, err := model.Query[models.Customer]().WhereEq("email", row.CustomerEmail).First(ctx)
		if db.IsNotFound(err) {
			invalid.Add(fmt.Sprintf("%d.customer_email", i), "No customer has this email address.")

			continue
		}
		if err != nil {
			return nil, nil, err
		}

		tickets = append(tickets, models.Ticket{
			CustomerID: customer.ID,
			Subject:    row.Subject,
			Body:       row.Body,
			Priority:   max(row.Priority, models.PriorityLow),
			Channel:    models.ChannelWeb,
		})
	}

	return tickets, invalid, nil
}
