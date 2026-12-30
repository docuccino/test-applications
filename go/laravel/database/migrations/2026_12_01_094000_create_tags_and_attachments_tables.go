package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTagsAndAttachmentsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "tags", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("color").Length(7)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "taggables", func(table *schema.Blueprint) {
		table.ForeignID("tag_id").Constrained().CascadeOnDelete()
		table.Morphs("taggable")

		table.Unique("tag_id", "taggable_type", "taggable_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "attachments", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.Morphs("attachable")
		table.String("name")
		table.String("path")
		table.String("content_type")
		table.BigInteger("size")
		table.Timestamps()
	})
}
