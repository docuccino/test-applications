package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCustomersTable(ctx context.Context) error {
	return schema.Create(ctx, "customers", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name")
		table.String("email").Unique()
		table.String("phone").Nullable()
		table.String("website").Nullable()
		table.String("plan")
		table.Decimal("credit_limit", 12, 2)
		table.Date("customer_since").Nullable()
		table.String("address_line1")
		table.String("address_line2").Nullable()
		table.String("address_city")
		table.String("address_postal_code")
		table.String("address_country")
		table.Text("internal_notes").Nullable()
		table.Timestamps()
		table.SoftDeletes()
	})
}
