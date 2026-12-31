// Package seeders fills a new database with something to look at.
package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

// People are the accounts of the demo, one of each kind. The factory gives
// them all the password "password".
//
// Deliberate: everybody can read that password here. It is for a database on
// your own machine. A real application never seeds accounts where others can
// reach them.
var People = []models.User{
	{Name: "Robin Field", Email: "admin@example.com", Role: models.RoleSupervisor, Admin: true},
	{Name: "Alex Moss", Email: "agent@example.com", Role: models.RoleAgent},
	{Name: "Kit Lane", Email: "billing@example.com", Role: models.RoleBilling},
	{Name: "Noor Hill", Email: "technician@example.com", Role: models.RoleTechnician},
	{Name: "Kim Vale", Email: "customer@example.com", Role: models.RoleCustomer},
}

func database(ctx context.Context) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, fill := range []func(context.Context) error{people, screens, desk, storerooms} {
			if err := fill(ctx); err != nil {
				return err
			}
		}

		return nil
	})
}

func people(ctx context.Context) error {
	for _, person := range People {
		if _, err := factories.User.Create(ctx, func(user *models.User) {
			user.Name, user.Email, user.Role, user.Admin = person.Name, person.Email, person.Role, person.Admin
		}); err != nil {
			return err
		}
	}

	return nil
}

// screens makes the account of the screens. Nobody signs in with it: the
// password is random, and a screen has a key.
func screens(ctx context.Context) error {
	password, err := hash.Make(ctx, str.Random(40))
	if err != nil {
		return err
	}
	_, err = factories.User.Create(ctx, func(user *models.User) {
		user.Name, user.Email, user.Role = "Service desk", "desk@example.com", models.RoleCustomer
		user.Screen, user.Password = true, password
	})

	return err
}

// desk makes customers with tickets, articles, and something to pay.
func desk(ctx context.Context) error {
	author, err := model.Query[models.User]().WhereEq("email", "agent@example.com").First(ctx)
	if err != nil {
		return err
	}
	team, err := factories.Team.Create(ctx, func(team *models.Team) { team.Name, team.Slug = "First line", "first-line" })
	if err != nil {
		return err
	}
	if err := model.AttachTo(ctx, &team, "members", author.ID); err != nil {
		return err
	}

	for _, name := range []string{"Riverside Bakery", "Hillside Books", "Oak Street Cycles"} {
		customer, err := factories.Customer.Create(ctx, func(customer *models.Customer) { customer.Name = name })
		if err != nil {
			return err
		}
		ticket, err := factories.Ticket.For(customer).Create(ctx, func(ticket *models.Ticket) {
			ticket.Subject, ticket.Body = "The printer prints nothing", "It worked until this morning."
			ticket.TeamID = &team.ID
		})
		if err != nil {
			return err
		}
		if _, err := factories.Comment.For(ticket).For(author).Create(ctx, func(comment *models.Comment) {
			comment.Body = "Is the cable in?"
		}); err != nil {
			return err
		}
		if _, err := factories.Invoice.For(customer).Create(ctx); err != nil {
			return err
		}
	}
	if _, err := factories.Credit.Create(ctx); err != nil {
		return err
	}

	_, err = factories.Article.For(author).State(factories.Published).Create(ctx, func(article *models.Article) {
		article.Title, article.Slug, article.Body = "Restart your router", "restart-your-router", "Pull the plug, count to ten, and put it back."
	})

	return err
}

// storerooms makes devices, and a course that customers can book.
func storerooms(ctx context.Context) error {
	storeroom, err := factories.Storeroom.Create(ctx, func(storeroom *models.Storeroom) { storeroom.Name = "Ground floor" })
	if err != nil {
		return err
	}
	maker, err := factories.Maker.Create(ctx, func(maker *models.Maker) {
		maker.Name, maker.SortName = "Northlight Networks", "Northlight"
	})
	if err != nil {
		return err
	}
	for i, name := range []string{"Front desk router", "Back office router"} {
		device, err := factories.Device.For(maker).Create(ctx, func(device *models.Device) {
			device.Name, device.InService, device.StoreroomID = name, i == 0, &storeroom.ID
		})
		if err != nil {
			return err
		}
		if err := model.CreateRelated(ctx, &device, &models.Inspection{Inspector: "Noor Hill", Grade: 4, InspectedAt: date.Now(ctx)}, "inspections"); err != nil {
			return err
		}
	}

	course, err := factories.Course.Create(ctx, func(course *models.Course) {
		course.Slug, course.Title = "first-router", "Your First Router"
	})
	if err != nil {
		return err
	}
	_, err = factories.Slot.For(course).CreateMany(ctx, 3)

	return err
}
