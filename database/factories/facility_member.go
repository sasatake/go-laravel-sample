package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var FacilityMember = factory.New(func(_ *factory.Faker) models.FacilityMember {
	return models.FacilityMember{Role: models.RoleOwner}
}).For(Facility).For(User)

func Staff(_ *factory.Faker, member *models.FacilityMember) {
	member.Role = models.RoleStaff
}
