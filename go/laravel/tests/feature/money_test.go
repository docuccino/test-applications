package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAnInvoiceShowsCents(t *testing.T) {
	client := tests.New(t)
	clerk, customer := client.Create(factories.User, with(models.RoleBilling, false)), client.Create(factories.Customer)
	in := client.ActingAs(&clerk)
	invoice := func(price string) object {
		return object{
			"customer_id": customer.ID, "number": "2027-0001", "currency": "EUR", "issued_on": "2026-12-01", "due_on": "2026-12-31",
			"lines": []object{{"description": "Setup", "quantity": 1000, "unit_price": price}},
		}
	}
	expect(t, in.PostJSON("/api/invoices", invoice("100000.01")), 422, "a price beyond the maximum")
	var made models.Invoice
	decode(t, in.PostJSON("/api/invoices", invoice("10.00")), &made)
	text := in.Get("/api/invoices/" + made.ID.String() + "/download").Body
	if !strings.Contains(text, "Setup: 10000.00\n") || !strings.Contains(text, "Total: EUR 10000.00\n") {
		t.Errorf("the invoice says %q", text)
	}
}

func TestAStatementHasTheChargesOfItsMonth(t *testing.T) {
	client := tests.New(t).TravelTo(time.Date(2026, time.December, 10, 9, 0, 0, 0, time.UTC))
	clerk, credit := client.Create(factories.User, with(models.RoleBilling, false)), client.Create(factories.Credit)
	for i, at := range []time.Time{
		time.Date(2026, time.September, 30, 23, 59, 59, 0, time.UTC),
		time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, time.October, 31, 23, 59, 59, 0, time.UTC),
		time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC),
	} {
		if err := model.Create(client.Context(), &models.CreditCharge{CreditID: credit.ID, Amount: 100, Reference: fmt.Sprint(i), CreatedAt: at, UpdatedAt: at}); err != nil {
			t.Fatal(err)
		}
	}
	var statement struct{ Credit models.Credit }
	decode(t, client.ActingAs(&clerk).GetJSON("/api/credits/1/statements/2026-10"), &statement)
	if got := statement.Credit.Charges; len(got) != 2 || got[0].Reference != "1" || got[1].Reference != "2" {
		t.Errorf("the statement of October has %+v", got)
	}
}
