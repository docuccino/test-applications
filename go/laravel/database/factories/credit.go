package factories

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

var Credit = factory.New(func(fake *factory.Faker) models.Credit {
	return models.Credit{
		Holder:    fake.Name(),
		Balance:   5000,
		ExpiresOn: date.Date{Year: 2029, Month: time.December, Day: 31},
	}
})
