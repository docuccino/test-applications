package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTicketsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "tickets", func(table *schema.Blueprint) {
		table.ID()
		table.String("reference").Unique()
		table.String("message_id").Nullable().Unique()
		table.ForeignUUID("customer_id").Constrained()
		table.ForeignID("team_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("assignee_id").Nullable().References("users").NullOnDelete()
		table.String("subject")
		table.Text("body")
		table.String("status").Default("open")
		table.Integer("priority")
		table.String("channel")
		table.Date("due_on").Nullable()
		table.Timestamp("resolved_at").Nullable()
		table.Timestamps()
		table.SoftDeletes()

		table.Index("status", "priority")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "comments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("ticket_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained()
		table.Text("body")
		table.Boolean("internal").Default(false)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "ratings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("ticket_id").Unique().Constrained().CascadeOnDelete()
		table.Integer("score")
		table.Text("remark").Nullable()
		table.Timestamps()
	})
}
