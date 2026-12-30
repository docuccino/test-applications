package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	querybuilder "github.com/spatie/laravel-query-builder-go"

	"app/accounts"
	"app/actions"
	"app/database/migrations"
	"app/database/seeders"
	"app/features"
	"app/lang"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/workflows"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Packages: []laravel.Package{querybuilder.New()},
		Users:    []laravel.UserProvider{laravel.Users[models.User](accounts.Users{})},

		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
			m.API.Append(web.MiddlewareFunc(wellFormedQuery))
			m.Tokens = true
			m.StatefulAPI = true
			m.TokenPrefix = "helpdesk_"
			m.Global.Append(web.WrapMiddleware(serverTiming))
		},
		Views:        resources.Views,
		Translations: lang.Files,
		Errors:       errorsOf,
		Password:     rule.Password.Min(10).MixedCase().Numbers().Symbols(),

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Seeders:    seeders.All,

		Features:     features.All,
		Searchable:   []any{models.Maker{}},
		Morphs:       []any{models.Ticket{}, models.Comment{}, models.Article{}, models.Device{}, models.Course{}},
		SlackActions: actions.All,
		Workflows:    workflows.All,

		Services: laravel.BuildServices(services.New),
	}
}
