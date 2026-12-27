package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_11_222258_add_is_admin_to_users_table", Run: addIsAdminToUsersTable},
	{Name: "2026_12_26_231232_create_facilities_table", Run: createFacilitiesTable},
	{Name: "2026_12_26_231237_create_facility_members_table", Run: createFacilityMembersTable},
	{Name: "2026_12_26_231243_create_sauna_rooms_table", Run: createSaunaRoomsTable},
	{Name: "2026_12_26_231247_create_water_baths_table", Run: createWaterBathsTable},
}
