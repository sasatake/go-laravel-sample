package factories

import (
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

// Facility makes a published facility near Tokyo.
var Facility = factory.New(func(fake *factory.Faker) models.Facility {
	return models.Facility{
		Slug:           fake.Unique().Slug(),
		Name:           fake.Company(),
		Description:    fake.Paragraph(),
		Address:        fake.StreetAddress(),
		Latitude:       numeric.MustParse("35.681236"),
		Longitude:      numeric.MustParse("139.767125"),
		Timezone:       "Asia/Tokyo",
		HasOutdoorRest: fake.Boolean(50),
		Status:         models.FacilityPublished,
	}
})

func Draft(_ *factory.Faker, facility *models.Facility) {
	facility.Status = models.FacilityDraft
}
