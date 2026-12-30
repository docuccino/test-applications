package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createArticlesTables(ctx context.Context) error {
	if err := schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("parent_id").Nullable().References("categories")
		table.String("name").Unique()
		table.Integer("position").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "articles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("category_id").Constrained()
		table.ForeignID("user_id").Constrained()
		table.String("title")
		table.String("slug").Unique()
		table.String("excerpt").Nullable()
		table.Text("body")
		table.String("status").Default("draft")
		table.Integer("helpful_votes").Default(0)
		table.Integer("unhelpful_votes").Default(0)
		table.Timestamp("published_at").Nullable()
		table.Timestamps()
	})
}
