// Package billing collects what customers owe.
package billing

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

// A Gateway charges cards. It charges once for each key, however often it is
// asked, and gives the first answer again. It knows nothing of our invoices, so
// each needs keys of its own. A [DeclinedError] means that no money was taken.
// After any other error nobody knows, until we ask again with the same key.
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
// The same key again gets the first receipt, and charges nothing. After a card
// was declined, another card needs another key.
func (c *Client) Pay(ctx context.Context, invoice *models.Invoice, key, token string) (Receipt, error) {
	payment, claimed, err := claim(ctx, invoice, key)
	if err != nil {
		return Receipt{}, err
	}
	if !claimed {
		var receipt *Receipt
		if payment, receipt, err = earlier(ctx, invoice, key); err != nil {
			return Receipt{}, err
		}
		if receipt != nil {
			return *receipt, nil
		}
	}

	// From here on it has to be finished, also when the client hangs up. If the
	// process stops halfway, the same key or the event of the payment provider
	// ends it.
	ctx = context.WithoutCancel(ctx)
	transaction, err := c.gateway.Charge(ctx, payment.GatewayKey(), token, invoice.Total, invoice.Currency)
	if err != nil {
		after := leave
		if _, declined := errors.AsType[*DeclinedError](err); declined {
			after = release
		}
		if err := after(ctx, &payment); err != nil {
			return Receipt{}, err
		}

		return Receipt{}, fmt.Errorf("paying invoice %s: %w", invoice.Number, refused(err))
	}

	receipt, err := settle(ctx, invoice, &payment, transaction)
	if err != nil {
		return Receipt{}, errors.Join(err, leave(ctx, &payment))
	}

	return receipt, nil
}

// Failed ends an attempt to pay, when the provider says that it took no money.
// The key is the one that the gateway got. Of an attempt that is not there any
// more, or that was for another key, it changes nothing.
func Failed(ctx context.Context, invoice *models.Invoice, key string) error {
	own, found := strings.CutPrefix(key, invoice.ID.String()+":")
	if !found {
		return nil
	}
	payment, err := model.Query[Payment]().WhereEq("invoice_id", invoice.ID).WhereEq("idempotency_key", own).WhereNull("receipt").First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	return release(ctx, &payment)
}

func refused(err error) error {
	if errors.Is(err, errUnreachable) {
		return &web.Error{
			Status:  http.StatusServiceUnavailable,
			Message: "Payments are down for a moment. Ask again with the same key.",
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
