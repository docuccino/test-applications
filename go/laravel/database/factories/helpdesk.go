package factories

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var Team = factory.New(func(fake *factory.Faker) models.Team {
	name := fake.Unique().Company()

	return models.Team{
		Name:     name,
		Slug:     fmt.Sprintf("team-%d", fake.Unique().Number(1, 1_000_000)),
		Settings: db.NewJSON(models.TeamSettings{MaxOpen: 50}),
	}
})

var Tag = factory.New(func(fake *factory.Faker) models.Tag {
	return models.Tag{
		Name:  fmt.Sprintf("tag-%d", fake.Unique().Number(1, 1_000_000)),
		Color: models.Color{R: 30, G: 144, B: 255},
	}
})

var Category = factory.New(func(fake *factory.Faker) models.Category {
	return models.Category{Name: fmt.Sprintf("Category %d", fake.Unique().Number(1, 1_000_000))}
})

var Article = factory.New(func(fake *factory.Faker) models.Article {
	return models.Article{
		Title: fake.Sentence(),
		Slug:  fmt.Sprintf("article-%d", fake.Unique().Number(1, 1_000_000)),
		Body:  fake.Paragraph(),
	}
}).For(Category).For(User)

// Published puts an article on the site.
func Published(fake *factory.Faker, article *models.Article) {
	article.Status = models.ArticlePublished
	article.PublishedAt = new(fake.Now())
}

var Customer = factory.New(func(fake *factory.Faker) models.Customer {
	return models.Customer{
		Name:        fake.Company(),
		Email:       fake.Unique().Email(),
		Plan:        models.PlanStandard,
		CreditLimit: numeric.FromInt(500),
		Address: models.Address{
			Line1:      "1 Main Street",
			City:       "Springfield",
			PostalCode: "1234 AB",
			Country:    "NL",
		},
	}
})

var Ticket = factory.New(func(fake *factory.Faker) models.Ticket {
	return models.Ticket{
		Reference: models.TicketReference(int64(fake.Unique().Number(1, 999_999))),
		Subject:   fake.Sentence(),
		Body:      fake.Paragraph(),
		Status:    models.TicketOpen,
		Priority:  models.PriorityNormal,
		Channel:   models.ChannelEmail,
	}
}).For(Customer)

var Comment = factory.New(func(fake *factory.Faker) models.Comment {
	return models.Comment{Body: fake.Sentence()}
}).For(Ticket).For(User)

var Invoice = factory.New(func(fake *factory.Faker) models.Invoice {
	today := date.Of(fake.Now())

	return models.Invoice{
		Number:   fmt.Sprintf("2026-%04d", fake.Unique().Number(1, 9999)),
		Status:   models.InvoiceSent,
		Currency: "EUR",
		Total:    numeric.MustParse("120.50"),
		IssuedOn: today,
		DueOn:    today.AddDays(30),
	}
}).For(Customer)
