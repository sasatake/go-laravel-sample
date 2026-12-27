package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFacilitiesTable(ctx context.Context) error {
	return schema.Create(ctx, "facilities", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.String("name")
		table.Text("description")
		table.String("address")
		table.Decimal("latitude", 9, 6)
		table.Decimal("longitude", 9, 6)
		table.String("timezone").Default("Asia/Tokyo")
		table.Boolean("has_outdoor_rest").Default(false)
		table.Enum("status", "draft", "published").Default("draft")
		table.String("cover_image_path").Nullable()
		table.Timestamps()
	})
}
