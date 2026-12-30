package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCreditsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "credits", func(table *schema.Blueprint) {
		table.ID()
		table.String("holder")
		table.BigInteger("balance").Default(0)
		table.String("frozen_by").Nullable()
		table.String("partner").Nullable().Index()
		table.Date("expires_on")
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "credit_charges", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("credit_id").Constrained().CascadeOnDelete()
		table.BigInteger("amount")
		table.String("reference").Unique()
		table.Timestamps()
	})
}
