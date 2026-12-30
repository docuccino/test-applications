// Package billing collects what customers owe.
package billing

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

// A Gateway charges cards.
type Gateway interface {
	Charge(ctx context.Context, token string, amount numeric.Decimal, currency string) (string, error)
}

type Client struct {
	gateway Gateway
}

func NewClient(gateway Gateway) *Client {
	return &Client{gateway: gateway}
}

type Receipt struct {
	Transaction string          `json:"transaction"`
	Amount      numeric.Decimal `json:"amount"`
	Currency    string          `json:"currency"`
	Invoice     models.Invoice  `json:"invoice"`
}

// Pay charges the card for the whole invoice, and marks the invoice as paid.
func (c *Client) Pay(ctx context.Context, invoice *models.Invoice, token string) (Receipt, error) {
	if invoice.Status == models.InvoicePaid {
		return Receipt{}, ErrAlreadyPaid
	}
	if invoice.Status == models.InvoiceVoid {
		return Receipt{}, web.Errorf(http.StatusGone, "Invoice %s was voided.", invoice.Number)
	}

	transaction, err := c.charge(ctx, invoice, token)
	if err != nil {
		return Receipt{}, fmt.Errorf("paying invoice %s: %w", invoice.Number, err)
	}

	if err := model.Update(ctx, invoice, db.Values{
		"status":  models.InvoicePaid,
		"paid_at": date.Now(ctx),
	}); err != nil {
		return Receipt{}, err
	}

	return Receipt{Transaction: transaction, Amount: invoice.Total, Currency: invoice.Currency, Invoice: *invoice}, nil
}

func (c *Client) charge(ctx context.Context, invoice *models.Invoice, token string) (string, error) {
	transaction, err := c.gateway.Charge(ctx, token, invoice.Total, invoice.Currency)
	if errors.Is(err, errUnreachable) {
		return "", &web.Error{
			Status:  http.StatusServiceUnavailable,
			Message: "Payments are down for a moment.",
			Header:  http.Header{"Retry-After": {"30"}},
		}
	}

	return transaction, err
}

// RequirePlan checks that the customer pays for at least the plan.
func RequirePlan(customer *models.Customer, plan models.Plan) error {
	ranks := map[models.Plan]int{models.PlanFree: 0, models.PlanStandard: 1, models.PlanPremium: 2}
	if ranks[customer.Plan] < ranks[plan] {
		return &PlanError{Plan: customer.Plan, Required: plan}
	}

	return nil
}
