package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWaterBathsTable(ctx context.Context) error {
	return schema.Create(ctx, "water_baths", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("facility_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Decimal("temperature_c", 3, 1)
		table.SmallInteger("depth_cm").Nullable()
		table.Timestamps()
	})
}
