package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var WaterBath = factory.New(func(fake *factory.Faker) models.WaterBath {
	return models.WaterBath{
		Name:         fake.Word(),
		TemperatureC: fake.Decimal(10, 20, 1),
	}
}).For(Facility)
