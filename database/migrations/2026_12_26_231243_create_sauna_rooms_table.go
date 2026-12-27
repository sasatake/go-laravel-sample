package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSaunaRoomsTable(ctx context.Context) error {
	return schema.Create(ctx, "sauna_rooms", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("facility_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Enum("kind", "dry", "steam", "finnish")
		table.SmallInteger("temperature_c")
		table.SmallInteger("capacity")
		table.Boolean("self_loyly").Default(false)
		table.Timestamps()
	})
}
