package billing

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// patience is longer than the gateway takes to answer. After it, nobody is
// charging the card any more, so the same key may ask again.
const patience = time.Minute

// A Payment is one attempt to pay an invoice. Its key comes from the client, so
// that a request sent again is known for what it is. An attempt that took no
// money is deleted.
//
// An invoice stays "paying" as long as its payment may have taken money. There
// are three ways out: the answer of the gateway, also when the same key asks for
// it again, and an event of the provider that says that it succeeded or failed.
type Payment struct {
	model.Model

	ID        int64
	InvoiceID uuid.UUID
	Key       string `db:"idempotency_key"`
	// ChargingUntil is when the request that charges the card has surely ended.
	ChargingUntil time.Time
	// Receipt is empty until the card is charged.
	Receipt *db.JSON[Receipt]
	models.Timestamps
}

// GatewayKey is the key for the gateway, which knows of all invoices. Two
// clients may well choose the same key, such as "attempt-1".
func (p Payment) GatewayKey() string { return p.InvoiceID.String() + ":" + p.Key }

// claim takes an invoice for this payment only. It is one update with a
// condition, so of many requests at once a single one gets it.
func claim(ctx context.Context, invoice *models.Invoice, key string) (payment Payment, claimed bool, err error) {
	err = db.Transaction(ctx, func(ctx context.Context) error {
		changed, err := model.Query[models.Invoice]().
			WhereEq("id", invoice.ID).
			WhereEq("status", models.InvoiceSent).
			Update(ctx, db.Values{"status": models.InvoicePaying})
		if err != nil || changed == 0 {
			return err
		}

		claimed = true
		payment = Payment{InvoiceID: invoice.ID, Key: key, ChargingUntil: date.Now(ctx).Add(patience)}

		return model.Create(ctx, &payment)
	})

	return payment, claimed, err
}

// release gives the invoice back after a payment that took no money. A payment
// that is gone was released before, and the invoice may have a new one by now.
func release(ctx context.Context, payment *Payment) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deleted, err := model.Query[Payment]().WhereEq("id", payment.ID).WhereNull("receipt").Delete(ctx)
		if err != nil || deleted == 0 {
			return err
		}

		_, err = model.Query[models.Invoice]().
			WhereEq("id", payment.InvoiceID).
			WhereEq("status", models.InvoicePaying).
			Update(ctx, db.Values{"status": models.InvoiceSent})

		return err
	})
}

// leave keeps the invoice for this payment, because it may have taken money.
// Only the same key can go on with it.
func leave(ctx context.Context, payment *Payment) error {
	_, err := model.Query[Payment]().WhereEq("id", payment.ID).Update(ctx, db.Values{"charging_until": date.Now(ctx)})

	return err
}

// settle marks the invoice as paid, and keeps the receipt for a request that is
// sent again.
func settle(ctx context.Context, invoice *models.Invoice, payment *Payment, transaction string) (Receipt, error) {
	var receipt Receipt
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Refresh(ctx, invoice); err != nil {
			return err
		}
		// An event of the provider may have been faster.
		if invoice.Status != models.InvoicePaid {
			if err := model.Update(ctx, invoice, db.Values{"status": models.InvoicePaid, "paid_at": date.Now(ctx)}); err != nil {
				return err
			}
		}
		receipt = Receipt{Transaction: transaction, Amount: invoice.Total, Currency: invoice.Currency, Invoice: *invoice}
		_, err := model.Query[Payment]().WhereEq("id", payment.ID).Update(ctx, db.Values{"receipt": db.NewJSON(receipt)})

		return err
	})

	return receipt, err
}

// earlier looks for a payment of the same key, when the invoice could not be
// claimed. It gives the first receipt, or a payment without an answer to go on
// with, or the reason why neither is there.
func earlier(ctx context.Context, invoice *models.Invoice, key string) (Payment, *Receipt, error) {
	payment, err := model.Query[Payment]().WhereEq("invoice_id", invoice.ID).WhereEq("idempotency_key", key).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return payment, nil, err
	}
	if err == nil && payment.Receipt != nil {
		return payment, &payment.Receipt.V, nil
	}
	if err == nil {
		now := date.Now(ctx)
		taken, err := model.Query[Payment]().WhereEq("id", payment.ID).WhereNull("receipt").
			Where("charging_until", "<=", now).
			Update(ctx, db.Values{"charging_until": now.Add(patience)})
		if err != nil || taken > 0 {
			return payment, nil, err
		}
	}

	if err := model.Refresh(ctx, invoice); err != nil {
		return payment, nil, err
	}

	return payment, nil, unpayable(invoice)
}

// unpayable says why an invoice cannot be paid now.
func unpayable(invoice *models.Invoice) error {
	switch invoice.Status {
	case models.InvoicePaid:
		return ErrAlreadyPaid
	case models.InvoiceVoid:
		return web.Errorf(http.StatusGone, "Invoice %s was voided.", invoice.Number)
	case models.InvoiceDraft:
		return web.Errorf(http.StatusConflict, "Invoice %s was not sent yet.", invoice.Number)
	}

	return web.Errorf(http.StatusConflict, "Invoice %s is being paid. Ask again in a moment.", invoice.Number)
}
