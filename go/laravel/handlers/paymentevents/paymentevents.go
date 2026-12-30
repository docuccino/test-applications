// Package paymentevents hears from the payment provider what became of a payment.
package paymentevents

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/models"
)

type Event struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Invoice string `json:"invoice"`
	// Key is the one that we sent to the gateway. It says which attempt failed.
	Key string `json:"key"`
}

func (e *Event) Rules() validation.Rules {
	return validation.For(e,
		rule.Field(&e.ID, rule.Required, rule.Max(80)),
		rule.Field(&e.Type, rule.Required, rule.In("payment.succeeded", "payment.failed")),
		rule.Field(&e.Invoice, rule.Required),
		rule.Field(&e.Key, rule.When(e.Type == "payment.failed", rule.Required), rule.Max(200)),
	)
}

// unpaid are the invoices that an event can still settle. One is left in
// "paying" when we stopped while the card was charged.
var unpaid = []models.InvoiceStatus{models.InvoiceSent, models.InvoicePaying}

// Store marks an invoice as paid, or takes it back from an attempt that failed.
// The provider may send an event twice, or late, so one that changes nothing is
// no error.
func Store(r *web.Request) *web.Response {
	event, err := r.Validate[Event]()
	if err != nil {
		return web.Fail(err)
	}

	invoice, err := model.Query[models.Invoice]().WhereEq("number", event.Invoice).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if event.Type == "payment.succeeded" {
		_, err = model.Query[models.Invoice]().WhereEq("id", invoice.ID).WhereIn("status", unpaid).
			Update(r, db.Values{"status": models.InvoicePaid, "paid_at": date.Now(r)})
	} else {
		err = billing.Failed(r, &invoice, event.Key)
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Refresh(r, &invoice); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"event": event.ID, "status": invoice.Status}).WithStatus(http.StatusAccepted)
}
