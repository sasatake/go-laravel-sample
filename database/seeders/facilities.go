package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

const facilitySlug = "sauna-yuge"

func facilities(ctx context.Context) error {
	exists, err := model.Query[models.Facility]().WhereEq("slug", facilitySlug).Exists(ctx)
	if err != nil || exists {
		return err
	}

	facility := models.Facility{
		Slug:           facilitySlug,
		Name:           "サウナ ゆげ",
		Description:    "駅から歩いて5分の、静かなサウナ施設です。外気浴スペースで、ゆっくり休めます。",
		Address:        "東京都千代田区丸の内1-1-1",
		Latitude:       numeric.MustParse("35.681236"),
		Longitude:      numeric.MustParse("139.767125"),
		Timezone:       "Asia/Tokyo",
		HasOutdoorRest: true,
		Status:         models.FacilityPublished,
	}
	if err := model.Create(ctx, &facility); err != nil {
		return err
	}

	saunaRooms := []models.SaunaRoom{
		{FacilityID: facility.ID, Name: "メインサウナ", Kind: models.SaunaFinnish, TemperatureC: 90, Capacity: 16, SelfLoyly: true},
		{FacilityID: facility.ID, Name: "ドライサウナ", Kind: models.SaunaDry, TemperatureC: 100, Capacity: 10},
		{FacilityID: facility.ID, Name: "スチームサウナ", Kind: models.SaunaSteam, TemperatureC: 45, Capacity: 8},
	}
	for i := range saunaRooms {
		if err := model.Create(ctx, &saunaRooms[i]); err != nil {
			return err
		}
	}

	depth := 90
	waterBaths := []models.WaterBath{
		{FacilityID: facility.ID, Name: "水風呂", TemperatureC: numeric.MustParse("16.0"), DepthCm: &depth},
		{FacilityID: facility.ID, Name: "シングル水風呂", TemperatureC: numeric.MustParse("9.5")},
	}
	for i := range waterBaths {
		if err := model.Create(ctx, &waterBaths[i]); err != nil {
			return err
		}
	}

	return addOwner(ctx, &facility, "admin@example.com")
}

func addOwner(ctx context.Context, facility *models.Facility, email string) error {
	owner, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	member := models.FacilityMember{FacilityID: facility.ID, UserID: owner.ID, Role: models.RoleOwner}

	return model.Create(ctx, &member)
}
