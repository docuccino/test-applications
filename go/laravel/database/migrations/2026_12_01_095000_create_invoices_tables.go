package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInvoicesTables(ctx context.Context) error {
	if err := schema.Create(ctx, "invoices", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("customer_id").Constrained()
		table.String("number").Unique()
		table.String("status")
		table.Char("currency").Length(3)
		table.Decimal("total", 12, 2)
		table.Date("issued_on")
		table.Date("due_on")
		table.Timestamp("paid_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignUUID("invoice_id").Constrained().CascadeOnDelete()
		table.String("idempotency_key")
		table.Timestamp("charging_until")
		table.JSON("receipt").Nullable()
		table.Timestamps()

		table.Unique("invoice_id", "idempotency_key")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "invoice_lines", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignUUID("invoice_id").Constrained().CascadeOnDelete()
		table.String("description")
		table.Integer("quantity")
		table.Decimal("unit_price", 12, 2)
	})
}
