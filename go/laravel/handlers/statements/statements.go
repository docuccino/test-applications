package statements

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/models"
)

type Period struct {
	From   date.Date            `json:"from"`
	Until  date.Date            `json:"until"`
	Status models.InvoiceStatus `json:"status"`
}

func (f *Period) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.From, rule.Required),
		rule.Field(&f.Until, rule.Required, rule.AfterOrEqual(&f.From)),
		rule.Field(&f.Status, rule.In(models.InvoiceSent, models.InvoicePaid)),
	)
}

type Statement struct {
	Customer string                                   `json:"customer"`
	From     date.Date                                `json:"from"`
	Until    date.Date                                `json:"until"`
	Totals   map[models.InvoiceStatus]numeric.Decimal `json:"totals"`
	Invoices []Entry                                  `json:"invoices"`
}

type Entry struct {
	Number   string          `json:"number"`
	IssuedOn date.Date       `json:"issued_on"`
	Total    numeric.Decimal `json:"total"`
}

// Show adds up what a customer was billed in a period. It needs a paid plan.
func Show(r *web.Request) *web.Response {
	customer, err := model.FromRoute[models.Customer](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := billing.RequirePlan(&customer, models.PlanStandard); err != nil {
		return web.Fail(err)
	}

	period, err := r.Query[Period]()
	if err != nil {
		return web.Fail(err)
	}

	invoices, err := model.Related[models.Invoice](&customer, "invoices").
		WhereBetween("issued_on", period.From, period.Until).
		WhereEqIf(period.Status != "", "status", period.Status).
		OrderBy("issued_on").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	statement := Statement{
		Customer: customer.Name,
		From:     period.From,
		Until:    period.Until,
		Totals:   map[models.InvoiceStatus]numeric.Decimal{},
		Invoices: make([]Entry, 0, len(invoices)),
	}
	for _, invoice := range invoices {
		statement.Totals[invoice.Status] = statement.Totals[invoice.Status].Add(invoice.Total)
		statement.Invoices = append(statement.Invoices, Entry{invoice.Number, invoice.IssuedOn, invoice.Total})
	}

	return web.JSON(statement)
}
