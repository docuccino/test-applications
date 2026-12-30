package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDevicesTables(ctx context.Context) error {
	if err := schema.Create(ctx, "makers", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("sort_name")
		table.Char("country").Length(2)
		table.Date("founded_on")
		table.Date("closed_on").Nullable()
		table.String("website").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "storerooms", func(table *schema.Blueprint) {
		table.ULID("id").Primary()
		table.String("name")
		table.SmallInteger("floor")
		table.IPAddress("sensor_address").Nullable()
		table.Binary("calibration").Nullable()
		table.JSON("settings")
		table.Float("climate_temperature")
		table.Float("climate_humidity")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "devices", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("maker_id").Constrained()
		table.ForeignULID("storeroom_id").Nullable().Constrained().NullOnDelete()
		table.String("serial_number").Unique()
		table.String("name")
		table.String("kind")
		table.Double("dimensions_height_cm")
		table.Double("dimensions_width_cm")
		table.Decimal("replacement_value", 12, 2)
		table.JSON("colors").Nullable()
		table.String("photo_path").Nullable()
		table.Date("purchased_on").Nullable()
		table.Boolean("in_service").Default(false)
		table.String("partner").Nullable().Index()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "inspections", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignUUID("device_id").Constrained().CascadeOnDelete()
		table.String("inspector")
		table.SmallInteger("grade")
		table.JSON("findings")
		table.Timestamp("inspected_at")
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "loans", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignUUID("device_id").Constrained().CascadeOnDelete()
		table.String("borrower")
		table.String("courier_code")
		table.Date("starts_on")
		table.Date("due_on")
		table.Timestamps()
	})
}
