// Package billing collects what customers owe.
package billing

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

// A Gateway charges cards. It charges once for each key, however often it is
// asked. An error means that no money was taken.
type Gateway interface {
	Charge(ctx context.Context, key, token string, amount numeric.Decimal, currency string) (string, error)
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
// The same key again gets the first receipt, and charges nothing.
func (c *Client) Pay(ctx context.Context, invoice *models.Invoice, key, token string) (Receipt, error) {
	payment, claimed, err := claim(ctx, invoice, key)
	if err != nil {
		return Receipt{}, err
	}
	if !claimed {
		return earlier(ctx, invoice, key)
	}

	// From here on it has to be finished, also when the client hangs up. If the
	// process stops halfway, the event of the payment provider ends it.
	ctx = context.WithoutCancel(ctx)
	transaction, err := c.gateway.Charge(ctx, key, token, invoice.Total, invoice.Currency)
	if err != nil {
		if err := release(ctx, &payment); err != nil {
			return Receipt{}, err
		}

		return Receipt{}, fmt.Errorf("paying invoice %s: %w", invoice.Number, refused(err))
	}

	return settle(ctx, invoice, &payment, transaction)
}

func refused(err error) error {
	if errors.Is(err, errUnreachable) {
		return &web.Error{
			Status:  http.StatusServiceUnavailable,
			Message: "Payments are down for a moment.",
			Header:  http.Header{"Retry-After": {"30"}},
		}
	}

	return err
}

// RequirePlan checks that the customer pays for at least the plan.
func RequirePlan(customer *models.Customer, plan models.Plan) error {
	ranks := map[models.Plan]int{models.PlanFree: 0, models.PlanStandard: 1, models.PlanPremium: 2}
	if ranks[customer.Plan] < ranks[plan] {
		return &PlanError{Plan: customer.Plan, Required: plan}
	}

	return nil
}
