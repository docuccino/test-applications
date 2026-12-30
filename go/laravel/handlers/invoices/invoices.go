package invoices

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/policies"
)

type StoreInvoice struct {
	CustomerID uuid.UUID     `json:"customer_id"`
	Number     string        `json:"number"`
	Currency   string        `json:"currency" transform:"uppercase"`
	IssuedOn   date.Date     `json:"issued_on"`
	DueOn      date.Date     `json:"due_on"`
	Lines      []InvoiceLine `json:"lines"`
}

func (StoreInvoice) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.ManageInvoices())
}

func (f *StoreInvoice) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomerID, rule.Required, model.Exists[models.Customer]().Where("deleted_at", nil)),
		rule.Field(&f.Number, rule.Required, rule.Regex(`^[0-9]{4}-[0-9]{4}$`), model.Unique[models.Invoice]()),
		rule.Field(&f.Currency, rule.Required, rule.In("EUR", "USD", "GBP")),
		rule.Field(&f.IssuedOn, rule.Required),
		rule.Field(&f.DueOn, rule.Required, rule.After(&f.IssuedOn)),
		rule.Field(&f.Lines, rule.Required, rule.Min(1), rule.Max(50)),
	)
}

type InvoiceLine struct {
	Description string          `json:"description"`
	Quantity    int             `json:"quantity"`
	UnitPrice   numeric.Decimal `json:"unit_price"`
}

func (l *InvoiceLine) Rules() validation.Rules {
	return validation.For(l,
		rule.Field(&l.Description, rule.Required, rule.Max(200)),
		rule.Field(&l.Quantity, rule.Required, rule.Between(1, 1000)),
		rule.Field(&l.UnitPrice, rule.Required, rule.Decimal(2), rule.Min(0)),
	)
}

// Index lists the invoices, the newest first.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageInvoices()); err != nil {
		return web.Fail(err)
	}

	var filters struct {
		Status  models.InvoiceStatus `json:"status"`
		Overdue bool                 `json:"overdue"`
		PerPage int                  `json:"per_page"`
	}
	filters.PerPage = 15
	if err := r.QueryInto(&filters,
		rule.Field(&filters.Status, rule.In(models.InvoiceDraft, models.InvoiceSent, models.InvoicePaying, models.InvoicePaid, models.InvoiceVoid)),
		rule.Field(&filters.PerPage, rule.Between(1, 100)),
	); err != nil {
		return web.Fail(err)
	}

	invoices, err := model.Query[models.Invoice]().
		With(accounts.Readable(r, "customer")...).
		WhereEqIf(filters.Status != "", "status", filters.Status).
		When(filters.Overdue, func(q *model.Builder[models.Invoice]) *model.Builder[models.Invoice] {
			return q.WhereEq("status", models.InvoiceSent).WhereBeforeToday("due_on")
		}).
		Latest("issued_on").
		OrderByDesc("number").
		Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(invoices.WithQueryString())
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreInvoice]()
	if err != nil {
		return web.Fail(err)
	}

	invoice := models.Invoice{
		CustomerID: form.CustomerID,
		Number:     form.Number,
		Status:     models.InvoiceSent,
		Currency:   form.Currency,
		IssuedOn:   form.IssuedOn,
		DueOn:      form.DueOn,
	}
	lines := make([]models.InvoiceLine, 0, len(form.Lines))
	for _, line := range form.Lines {
		added := models.InvoiceLine{Description: line.Description, Quantity: line.Quantity, UnitPrice: line.UnitPrice}
		invoice.Total = invoice.Total.Add(added.Amount())
		lines = append(lines, added)
	}

	if err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &invoice); err != nil {
			return err
		}

		return model.CreateManyRelated(ctx, &invoice, lines)
	}); err != nil {
		return web.Fail(err)
	}
	invoice.Lines = lines

	return web.Created(invoice)
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageInvoices()); err != nil {
		return web.Fail(err)
	}

	invoice, err := model.Query[models.Invoice]().With(accounts.Readable(r, "customer", "lines")...).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(invoice)
}

// Download writes an invoice out as text.
func Download(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageInvoices()); err != nil {
		return web.Fail(err)
	}

	invoice, err := model.Query[models.Invoice]().With("customer", "lines").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	var text strings.Builder
	fmt.Fprintf(&text, "Invoice %s for %s\n\n", invoice.Number, invoice.Customer.Name)
	for _, line := range invoice.Lines {
		fmt.Fprintf(&text, "%d x %s: %s\n", line.Quantity, line.Description, line.Amount())
	}
	fmt.Fprintf(&text, "\nTotal: %s %s\n", invoice.Currency, invoice.Total)

	return web.Attachment("invoice-"+invoice.Number+".txt", strings.NewReader(text.String()))
}

// Destroy voids an invoice. A paid one stays as it is.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageInvoices()); err != nil {
		return web.Fail(err)
	}

	invoice, err := model.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}

	if invoice.Status == models.InvoicePaid {
		return web.Abortf(http.StatusConflict, "Invoice %s has been paid, so it can't be voided.", invoice.Number)
	}
	voided, err := model.Query[models.Invoice]().
		WhereEq("id", invoice.ID).
		WhereNotIn("status", []models.InvoiceStatus{models.InvoicePaying, models.InvoicePaid}).
		Update(r, db.Values{"status": models.InvoiceVoid})
	if err != nil {
		return web.Fail(err)
	}
	if voided == 0 {
		return web.Abortf(http.StatusConflict, "Invoice %s is being paid.", invoice.Number)
	}
	invoice.Status = models.InvoiceVoid

	return web.JSON(invoice)
}
