package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func keepWhatWasSaidOnTickets(ctx context.Context) error {
	return schema.Alter(ctx, "tickets", func(table *schema.Blueprint) {
		table.JSON("contact").Nullable()
		table.Text("status_reason").Nullable()
	})
}
