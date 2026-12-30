package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTeamsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "teams", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("slug").Unique()
		table.String("email").Nullable()
		table.JSON("settings")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "team_user", func(table *schema.Blueprint) {
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("role").Default("agent")
		table.Timestamps()

		table.Unique("team_id", "user_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "sla_policies", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("team_id").Unique().Constrained().CascadeOnDelete()
		table.Integer("first_response_minutes")
		table.Integer("resolution_minutes").Nullable()
		table.Boolean("business_hours").Default(true)
		table.Timestamps()
	})
}
