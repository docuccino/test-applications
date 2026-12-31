package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addIsScreenToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("is_screen").Default(false)
	})
}
