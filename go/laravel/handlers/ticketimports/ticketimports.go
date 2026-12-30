package ticketimports

import (
	"context"
	"fmt"
	"net/http"
	"unicode/utf8"
	"uuid"

	"go.laravel.com/db"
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

// Store takes over tickets from another helpdesk, as a JSON array. It takes all
// of them or none, so that the same file can be sent again.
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
	err = db.Transaction(r, func(ctx context.Context) error {
		for i := range tickets {
			if err := ticketing.Open(ctx, &tickets[i], nil); err != nil {
				return err
			}
			result.Tickets = append(result.Tickets, tickets[i].Reference)
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	result.Imported = len(result.Tickets)

	return responses.Accepted(result)
}

// check notes what is wrong with the row at an index. Another helpdesk may have
// been less strict, so a subject can be short, and a body can be missing. A row
// without a priority gets the lowest.
func (r row) check(at int, invalid *validation.Errors) {
	if length := utf8.RuneCountInString(r.Subject); length < 1 || length > 150 {
		invalid.Add(fmt.Sprintf("%d.subject", at), "The subject must have between 1 and 150 characters.")
	}
	if utf8.RuneCountInString(r.Body) > 10_000 {
		invalid.Add(fmt.Sprintf("%d.body", at), "The body must not have more than 10000 characters.")
	}
	if r.Priority < 0 || r.Priority > models.PriorityUrgent {
		invalid.Add(fmt.Sprintf("%d.priority", at), "The priority must be between 1 and 4.")
	}
}

// match finds the customer behind each row, and notes what is wrong with the rows.
func match(ctx context.Context, rows []row) ([]models.Ticket, validation.Errors, error) {
	var tickets []models.Ticket
	var invalid validation.Errors
	for i, row := range rows {
		row.check(i, &invalid)
		customer, err := models.Customers().WhereEq("email", row.CustomerEmail).First(ctx)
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
