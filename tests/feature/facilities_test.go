package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsCanSeeThePublishedFacility(t *testing.T) {
	client := tests.New(t)
	facility := client.Create(factories.Facility)
	first := client.Create(factories.SaunaRoom.For(facility))
	client.Create(factories.SaunaRoom.For(facility))
	client.Create(factories.WaterBath.For(facility))

	client.Get("/facility").
		AssertOK().
		AssertInertia("facilities/Show").
		AssertTitle(facility.Name+" · Laravel").
		AssertProp("facility.name", facility.Name).
		AssertPropCount("saunaRooms", 2).
		AssertProp("saunaRooms.0.id", first.ID).
		AssertPropCount("waterBaths", 1)
}

func TestTheFacilityPageIsNotFoundWithoutAFacility(t *testing.T) {
	client := tests.New(t)

	client.Get("/facility").AssertNotFound()
}

func TestADraftFacilityIsOnlyVisibleToItsMembersAndAdmins(t *testing.T) {
	client := tests.New(t)
	facility := client.Create(factories.Facility.State(factories.Draft))
	member := client.Create(factories.FacilityMember.For(facility))
	other := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))

	client.Get("/facility").AssertNotFound()
	client.ActingAs(&other).Get("/facility").AssertNotFound()
	client.ActingAs(member.User).Get("/facility").AssertOK()
	client.ActingAs(&admin).Get("/facility").AssertOK()
}

func TestAUserCanBeAMemberOfAFacilityOnlyOnce(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.FacilityMember)

	duplicate := models.FacilityMember{FacilityID: member.FacilityID, UserID: member.UserID, Role: models.RoleStaff}
	err := model.Create(client.Context(), &duplicate)
	if !db.IsUniqueViolation(err) {
		t.Fatalf("creating a second membership returned %v, want a unique violation", err)
	}
}

func TestTheFacilitySeederMakesTheAdminAnOwnerAndCanRunAgain(t *testing.T) {
	client := tests.New(t)

	client.Seed("database", "facilities").Seed("facilities")

	client.AssertDatabaseCount("facilities", 1).
		AssertDatabaseCount("sauna_rooms", 3).
		AssertDatabaseCount("water_baths", 2).
		AssertDatabaseCount("facility_members", 1)

	admin, err := model.Query[models.User]().WhereEq("email", "admin@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("facility_members", db.Values{"user_id": admin.ID, "role": models.RoleOwner})

	client.Get("/facility").AssertOK().AssertProp("facility.slug", "sauna-yuge")
}
