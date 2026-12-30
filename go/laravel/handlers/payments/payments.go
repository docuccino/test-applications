package payments

import (
	"log/slog"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

type StorePayment struct {
	Token string `json:"token"`
}

func (f *StorePayment) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Token, rule.Required, rule.StartsWith("tok_"), rule.ASCII))
}

// Store pays an invoice with a card. The Idempotency-Key header names the
// payment, so the same one sent twice charges once and gets the first answer.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageInvoices()); err != nil {
		return web.Fail(err)
	}

	invoice, err := model.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StorePayment]()
	if err != nil {
		return web.Fail(err)
	}

	attempt := r.Header.Get("Idempotency-Key")
	if attempt == "" || len(attempt) > 100 {
		return web.Abortf(http.StatusBadRequest, "Send an Idempotency-Key header of at most 100 characters.")
	}

	receipt, err := services.From(r).Billing.Pay(r, &invoice, attempt, form.Token)
	if err != nil {
		return web.Fail(err)
	}

	slog.InfoContext(r, "invoice paid", "invoice", invoice.Number, "attempt", attempt)

	return web.Created(receipt).WithHeader("Idempotency-Key", attempt)
}
