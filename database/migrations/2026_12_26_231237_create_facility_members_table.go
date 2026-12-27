package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFacilityMembersTable(ctx context.Context) error {
	return schema.Create(ctx, "facility_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("facility_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Enum("role", "owner", "staff")
		table.Timestamps()

		table.Unique("facility_id", "user_id")
	})
}
