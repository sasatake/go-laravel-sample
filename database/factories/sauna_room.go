package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var SaunaRoom = factory.New(func(fake *factory.Faker) models.SaunaRoom {
	return models.SaunaRoom{
		Name:         fake.Word(),
		Kind:         models.SaunaFinnish,
		TemperatureC: fake.Number(80, 100),
		Capacity:     fake.Number(6, 20),
		SelfLoyly:    fake.Boolean(50),
	}
}).For(Facility)
