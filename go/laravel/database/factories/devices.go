package factories

import (
	"fmt"
	"net/netip"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var Maker = factory.New(func(fake *factory.Faker) models.Maker {
	return models.Maker{
		Name:      fake.Name(),
		SortName:  fake.LastName(),
		Country:   "NL",
		FoundedOn: date.Date{Year: 1985, Month: time.March, Day: 30},
	}
})

var Storeroom = factory.New(func(fake *factory.Faker) models.Storeroom {
	return models.Storeroom{
		Name:          fmt.Sprintf("Storeroom %d", fake.Unique().Number(1, 1_000_000)),
		Floor:         1,
		SensorAddress: new(netip.MustParseAddr("10.0.4.17")),
		Calibration:   []byte{0x01, 0xFE, 0x10},
		Settings:      db.NewJSON(map[string]any{"lux": 50, "staffed_only": false}),
		Climate:       models.Reading{Temperature: 19.5, Humidity: 48},
	}
})

var Device = factory.New(func(fake *factory.Faker) models.Device {
	return models.Device{
		SerialNumber:     fmt.Sprintf("2025.%06d", fake.Unique().Number(1, 999_999)),
		Name:             fake.Sentence(),
		Kind:             models.Router,
		Dimensions:       models.Dimensions{HeightCm: 73.5, WidthCm: 92},
		ReplacementValue: numeric.FromInt(125),
	}
}).For(Maker)

var Inspection = factory.New(func(fake *factory.Faker) models.Inspection {
	return models.Inspection{
		Inspector:   fake.Name(),
		Grade:       3,
		Findings:    db.NewJSON([]models.Finding{{Area: "case", Severity: 1, Actions: []string{}}}),
		InspectedAt: fake.Now(),
	}
})

var Loan = factory.New(func(fake *factory.Faker) models.Loan {
	return models.Loan{
		Borrower:    fake.Company(),
		CourierCode: "VAN12",
		StartsOn:    date.Of(fake.Now()),
		DueOn:       date.Of(fake.Now().AddDate(0, 3, 0)),
	}
})

var Topic = factory.New(func(fake *factory.Faker) models.Topic {
	return models.Topic{Name: fmt.Sprintf("Topic %d", fake.Unique().Number(1, 1_000_000))}
})

var Course = factory.New(func(fake *factory.Faker) models.Course {
	return models.Course{
		Slug:     fmt.Sprintf("course-%d", fake.Unique().Number(1, 1_000_000)),
		Title:    fake.Sentence(),
		Stage:    models.StageOpen,
		StartsOn: date.Of(fake.Now().AddDate(0, -1, 0)),
		EndsOn:   date.Of(fake.Now().AddDate(0, 4, 0)),
	}
})

var Slot = factory.New(func(fake *factory.Faker) models.Slot {
	return models.Slot{
		StartsAt:   fake.Now().AddDate(0, 0, 7),
		Capacity:   10,
		PriceCents: 1750,
	}
}).For(Course)

var Booking = factory.New(func(fake *factory.Faker) models.Booking {
	return models.Booking{
		Name:  fake.Name(),
		Email: fake.Unique().Email(),
		Seats: 2,
	}
}).For(Slot)
