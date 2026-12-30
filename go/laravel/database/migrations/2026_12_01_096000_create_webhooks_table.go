package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWebhooksTable(ctx context.Context) error {
	return schema.Create(ctx, "webhooks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("url")
		table.String("secret")
		table.JSON("events")
		table.JSON("headers").Nullable()
		table.Boolean("active").Default(true)
		table.Timestamp("last_delivered_at").Nullable()
		table.Timestamps()
	})
}
