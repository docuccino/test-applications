package ticketexports

import (
	"encoding/csv"
	"io"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
)

// Show streams every ticket, as CSV for a spreadsheet or as one JSON array.
func Show(r *web.Request) *web.Response {
	tickets := model.Query[models.Ticket]().Scope(models.CurrentTickets).LazyByID(r, 500)

	if r.Prefers("application/json", "text/csv") != "text/csv" {
		return web.StreamJSON(tickets)
	}

	return web.StreamDownload("tickets.csv", func(w io.Writer) error {
		rows := csv.NewWriter(w)
		if err := rows.Write([]string{"reference", "subject", "status", "priority"}); err != nil {
			return err
		}
		for ticket, err := range tickets {
			if err != nil {
				return err
			}
			if err := rows.Write([]string{
				ticket.Reference, responses.Cell(ticket.Subject), string(ticket.Status), ticket.Priority.Label(),
			}); err != nil {
				return err
			}
		}

		rows.Flush()

		return rows.Error()
	})
}

// Progress tells how far the queue has been worked through, one status at a time.
func Progress(r *web.Request) *web.Response {
	return web.StreamEvents(func(send func(web.Event) error) error {
		for _, status := range []models.TicketStatus{models.TicketOpen, models.TicketPending, models.TicketResolved} {
			count, err := model.Query[models.Ticket]().WhereEq("status", status).Count(r)
			if err != nil {
				return err
			}
			if err := send(web.Event{Name: "count", Data: map[string]any{"status": status, "tickets": count}}); err != nil {
				return err
			}
		}

		return nil
	})
}
