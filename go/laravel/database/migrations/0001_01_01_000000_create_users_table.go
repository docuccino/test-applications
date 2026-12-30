package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.String("role").Default("agent")
		table.Boolean("is_admin").Default(false)
		table.String("timezone").Default("UTC")
		table.JSON("preferences").Nullable()
		table.String("avatar_path").Nullable()
		table.Text("two_factor").Nullable()
		table.String("slack_id").Nullable().Unique()
		table.String("provider").Nullable()
		table.String("provider_id").Nullable()
		table.Timestamp("suspended_at").Nullable()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.RememberToken()
		table.Timestamps()

		table.Unique("provider", "provider_id")
	})
}
