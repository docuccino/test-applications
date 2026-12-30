package billing

import (
	"context"
	"net/http"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// A Payment is one attempt to pay an invoice. Its key comes from the client, so
// that a request sent again is known for what it is. An attempt that took no
// money is deleted, and its key can be used again.
type Payment struct {
	model.Model

	ID        int64
	InvoiceID uuid.UUID
	Key       string `db:"idempotency_key"`
	// Receipt is empty until the card is charged.
	Receipt *db.JSON[Receipt]
	models.Timestamps
}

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
		payment = Payment{InvoiceID: invoice.ID, Key: key}

		return model.Create(ctx, &payment)
	})

	return payment, claimed, err
}

// release gives the invoice back after a payment that took no money.
func release(ctx context.Context, payment *Payment) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Delete(ctx, payment); err != nil {
			return err
		}

		_, err := model.Query[models.Invoice]().
			WhereEq("id", payment.InvoiceID).
			WhereEq("status", models.InvoicePaying).
			Update(ctx, db.Values{"status": models.InvoiceSent})

		return err
	})
}

// settle marks the invoice as paid, and keeps the receipt for a request that is
// sent again.
func settle(ctx context.Context, invoice *models.Invoice, payment *Payment, transaction string) (Receipt, error) {
	var receipt Receipt
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, invoice, db.Values{"status": models.InvoicePaid, "paid_at": date.Now(ctx)}); err != nil {
			return err
		}
		receipt = Receipt{Transaction: transaction, Amount: invoice.Total, Currency: invoice.Currency, Invoice: *invoice}

		return model.Update(ctx, payment, db.Values{"receipt": db.NewJSON(receipt)})
	})

	return receipt, err
}

// earlier answers for an invoice that could not be claimed: with the first
// receipt when it was paid with the same key, and otherwise with the reason.
func earlier(ctx context.Context, invoice *models.Invoice, key string) (Receipt, error) {
	payment, err := model.Query[Payment]().WhereEq("invoice_id", invoice.ID).WhereEq("idempotency_key", key).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return Receipt{}, err
	}
	if err == nil && payment.Receipt != nil {
		return payment.Receipt.V, nil
	}

	if err := model.Refresh(ctx, invoice); err != nil {
		return Receipt{}, err
	}
	switch invoice.Status {
	case models.InvoicePaid:
		return Receipt{}, ErrAlreadyPaid
	case models.InvoiceVoid:
		return Receipt{}, web.Errorf(http.StatusGone, "Invoice %s was voided.", invoice.Number)
	case models.InvoiceDraft:
		return Receipt{}, web.Errorf(http.StatusConflict, "Invoice %s was not sent yet.", invoice.Number)
	}

	return Receipt{}, web.Errorf(http.StatusConflict, "Invoice %s is being paid. Ask again in a moment.", invoice.Number)
}
