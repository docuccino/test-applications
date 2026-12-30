package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCoursesTables(ctx context.Context) error {
	if err := schema.Create(ctx, "courses", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.String("title")
		table.Text("summary").Nullable()
		table.TinyInteger("stage").Default(0)
		table.Date("starts_on")
		table.Date("ends_on")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "course_device", func(table *schema.Blueprint) {
		table.ForeignID("course_id").Constrained().CascadeOnDelete()
		table.ForeignUUID("device_id").Constrained().CascadeOnDelete()
		table.Integer("position").Default(0)
		table.Text("instructions").Nullable()
		table.Timestamps()

		table.Primary("course_id", "device_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "topics", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "topicables", func(table *schema.Blueprint) {
		table.ForeignID("topic_id").Constrained().CascadeOnDelete()
		table.String("topicable_type")
		table.String("topicable_id")

		table.Unique("topic_id", "topicable_type", "topicable_id")
	})
}
