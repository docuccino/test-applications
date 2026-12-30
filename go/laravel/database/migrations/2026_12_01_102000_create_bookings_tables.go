package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBookingsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "slots", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("course_id").Constrained().CascadeOnDelete()
		table.Timestamp("starts_at")
		table.Integer("capacity")
		table.Integer("price_cents")
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "bookings", func(table *schema.Blueprint) {
		table.ULID("id").Primary()
		table.ForeignID("slot_id").Constrained()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("name")
		table.String("email")
		table.Text("phone").Nullable()
		table.Integer("seats")
		table.String("status").Default("confirmed")
		table.Timestamps()
	})
}
