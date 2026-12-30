package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/accounts"
	"app/delivery"
	"app/handlers/articles"
	"app/handlers/articlevotes"
	"app/handlers/assignees"
	"app/handlers/attachments"
	"app/handlers/categories"
	"app/handlers/comments"
	"app/handlers/covers"
	"app/handlers/creditcharges"
	"app/handlers/credits"
	"app/handlers/creditstatements"
	"app/handlers/customers"
	"app/handlers/inbound"
	"app/handlers/invoices"
	"app/handlers/legacy"
	"app/handlers/members"
	"app/handlers/paymentevents"
	"app/handlers/payments"
	"app/handlers/profile"
	"app/handlers/publications"
	"app/handlers/rates"
	"app/handlers/ratings"
	"app/handlers/reports"
	"app/handlers/resolutions"
	"app/handlers/search"
	"app/handlers/servicelevels"
	"app/handlers/statements"
	"app/handlers/status"
	"app/handlers/tags"
	"app/handlers/teams"
	"app/handlers/ticketexports"
	"app/handlers/ticketimports"
	"app/handlers/tickets"
	"app/handlers/tokens"
	"app/handlers/transitions"
	"app/handlers/users"
	"app/handlers/webhooks"
	"app/integrations"
	"app/problems"
	"app/services"
	"app/versions"
)

// API is what every application here offers, whatever it is written in. The
// routes that show Laravel itself are in framework.go.
func API(route *routing.Router, cfg *config.Config) {
	open := route.Middleware(accounts.Optional{})
	open.Get("/version", func(*web.Request) *web.Response {
		return web.JSON(map[string]string{"name": "Helpdesk API", "version": versions.Latest})
	})
	open.Get("/ping", func(*web.Request) *web.Response {
		return web.Text("pong")
	})
	open.Get("/status", status.Index)
	open.Get("/status/{component}", status.Show).
		Where("component", routing.In("database", "storage", "queue"))

	open.Post("/tokens", tokens.Store).Name("tokens.store").
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("tokens"))
	open.Post("/inbound/emails", inbound.Store).Middleware(integrations.RequireKey{})
	open.Post("/inbound/payments", paymentevents.Store).Middleware(integrations.RequireSignature{})

	knowledgeBase(route)

	signedIn := route.Middleware(auth.Authenticate{}, accounts.Active{}, accounts.Staff{})
	signedIn.Get("/search", search.Show).Name("search").
		Middleware(auth.RequireAnyScope("tickets:read", "tickets:write", "customers:read", "customers:write"))

	account(signedIn.Middleware(auth.RequireScopes("account")))
	ticketing(signedIn)
	customerRoutes(signedIn)
	billing(signedIn)
	teamRoutes(signedIn)
	administration(signedIn)

	terminals(open)
	portal(route)
	partnerRoutes(open.Domain("{partner}.partners.example.com").Prefix("/partners").Name("partners."))
	framework(route.Prefix("/framework").Name("framework."))
}

func knowledgeBase(route *routing.Router) {
	open := route.Middleware(accounts.Optional{})
	open.Get("/articles", articles.Index).Name("articles.index")
	open.Get("/articles/{article}", articles.Show).Name("articles.show")
	open.Get("/articles/{article}/cover", covers.Show).Name("articles.cover.show")
	open.Post("/articles/{article}/votes", articlevotes.Store).Name("articles.votes.store").
		Middleware(middleware.ThrottlePerMinute(20).WithBucket("votes"))
	open.Get("/categories", categories.Index).Name("categories.index")
	open.Get("/categories/{category}/articles", categories.Articles).Where("category", routing.Number)

	writing := route.Middleware(auth.Authenticate{}, accounts.Active{}, accounts.Staff{}, auth.RequireScopes("articles:write"))
	writing.Resource("articles", routing.Resource{
		Store:   articles.Store,
		Update:  articles.Update,
		Destroy: articles.Destroy,
	})
	writing.Prefix("/articles/{article}").Name("articles.").Group(func(route *routing.Router) {
		route.Singleton("publication", routing.Singleton{
			Store:   publications.Store,
			Destroy: publications.Destroy,
		})
		route.Post("/cover", covers.Store).Name("cover.store")
	})
	writing.Resource("categories", routing.Resource{
		Store:   categories.Store,
		Update:  categories.Update,
		Destroy: categories.Destroy,
	})
}

// passwordGuesses limits every route that says whether a password is right.
var passwordGuesses = middleware.ThrottlePerMinute(10).WithBucket("password-guesses")

func account(route *routing.Router) {
	route.Get("/tokens", tokens.Index).Name("tokens.index")
	route.Delete("/tokens/{token}", tokens.Destroy).Name("tokens.destroy")

	route.Singleton("profile", routing.Singleton{Show: profile.Show})
	route.Post("/profile/avatar", profile.StoreAvatarImage).Name("profile.avatar")

	guarded := route.Middleware(passwordGuesses)
	guarded.Singleton("profile", routing.Singleton{Update: profile.Update})
	guarded.Put("/profile/password", profile.ChangePassword).Name("profile.password")
}

func ticketing(route *routing.Router) {
	reading := route.Middleware(auth.RequireAnyScope("tickets:read", "tickets:write"))
	writing := route.Middleware(auth.RequireScopes("tickets:write"))

	reading.Get("/tickets", tickets.Index).Name("tickets.index")
	reading.Get("/tickets/export", ticketexports.Show).Name("tickets.export")
	reading.Get("/tickets/progress", ticketexports.Progress).Name("tickets.progress")
	reading.Get("/references/{reference}", tickets.ByReference).
		Where("reference", routing.Matches(`HD-[0-9]{6}`))
	reading.Get("/tickets/{ticket}", tickets.Show).Name("tickets.show").Where("ticket", routing.Number)

	writing.Post("/tickets", tickets.Store).Name("tickets.store")
	writing.Post("/tickets/import", ticketimports.Store).Name("tickets.import")
	writing.Post("/tickets/resolutions", resolutions.Store).Name("tickets.resolutions.store")

	reading.Prefix("/tickets/{ticket}").Name("tickets.").Where("ticket", routing.Number).Group(func(route *routing.Router) {
		route.Resource("comments", routing.Resource{Index: comments.Index, Show: comments.Show})
		route.Get("/rating", ratings.Show).Name("rating.show")
	})
	writing.Prefix("/tickets/{ticket}").Name("tickets.").Where("ticket", routing.Number).Group(func(route *routing.Router) {
		route.Patch("/", tickets.Update).Name("update")
		route.Delete("/", tickets.Destroy).Name("destroy")
		route.Post("/restore", tickets.Restore).Name("restore")
		route.Put("/assignee", assignees.Update).Name("assignee.update")
		route.Delete("/assignee", assignees.Destroy).Name("assignee.destroy")
		route.Post("/transitions", transitions.Store).Name("transitions.store")
		route.Put("/tags", tags.Replace).Name("tags.update")
		route.Post("/comments", comments.Store).Name("comments.store")
		route.Post("/attachments", attachments.Store).Name("attachments.store").
			Limits(web.Limits{Uploads: 30 << 20})
		route.Post("/rating", ratings.Store).Name("rating.store")
	})

	writing.Patch("/comments/{comment}", comments.Update).Name("comments.update")
	writing.Delete("/comments/{comment}", comments.Destroy).Name("comments.destroy")

	reading.Get("/attachments/{attachment}", attachments.Show).Name("attachments.show").Where("attachment", routing.UUID)
	writing.Delete("/attachments/{attachment}", attachments.Destroy).Name("attachments.destroy").Where("attachment", routing.UUID)
}

func customerRoutes(route *routing.Router) {
	reading := route.Middleware(auth.RequireAnyScope("customers:read", "customers:write"))
	reading.Resource("customers", routing.Resource{Index: customers.Index, Show: customers.Show})
	route.Middleware(auth.RequireScopes("customers:write")).Resource("customers", routing.Resource{
		Store:   customers.Store,
		Update:  customers.Update,
		Destroy: customers.Destroy,
	})
	reading.Get("/customers/{customer}/statement", statements.Show).Name("customers.statement").
		Middleware(auth.RequireAnyScope("billing:read", "billing:write"), accounts.Billing{})
}

func billing(route *routing.Router) {
	route.Prefix("/invoices").Name("invoices.").Group(func(route *routing.Router) {
		reading := route.Middleware(auth.RequireAnyScope("billing:read", "billing:write"), accounts.Billing{})
		reading.Get("/", invoices.Index).Name("index")
		reading.Get("/{invoice}", invoices.Show).Name("show")
		reading.Get("/{invoice}/download", invoices.Download).Name("download")

		writing := route.Middleware(auth.RequireScopes("billing:write"), accounts.Billing{})
		writing.Post("/", invoices.Store).Name("store")
		writing.Delete("/{invoice}", invoices.Destroy).Name("destroy")
		writing.Post("/{invoice}/payments", payments.Store).Name("payments.store")
	})

	route.Prefix("/credits").Name("credits.").Where("credit", routing.Number).Group(func(route *routing.Router) {
		reading := route.Middleware(auth.RequireAnyScope("billing:read", "billing:write"), accounts.Billing{})
		reading.Get("/{credit}", credits.Show).Name("show")
		reading.Get("/{credit}/statements/{month}", creditstatements.Show).Name("statements.show")

		writing := route.Middleware(auth.RequireScopes("billing:write"), accounts.Billing{})
		writing.Post("/", credits.Store).Name("store")
		writing.Delete("/{credit}", credits.Destroy).Name("destroy")
		writing.Post("/{credit}/charges", creditcharges.Store).Name("charges.store")
	})
}

// terminals are the card machines at the counters. They have one key, and the
// oldest of them cannot read a status.
func terminals(route *routing.Router) {
	route.Get("/rates/{currency}", rates.Show).Name("rates.show")

	machines := route.Middleware(integrations.RequireKey{})
	machines.Post("/terminals/{credit}/charges", creditcharges.Store).Name("terminals.charges.store").
		Where("credit", routing.Number).
		Middleware(problems.Hours(8, 20))
	machines.Get("/legacy/credits/{credit}/balance", legacy.Balance).Name("legacy.credits.balance").
		Where("credit", routing.Number)
}

func teamRoutes(route *routing.Router) {
	reading := route.Middleware(auth.RequireAnyScope("teams:read", "teams:write"))
	writing := route.Middleware(auth.RequireScopes("teams:write"))

	reading.Get("/teams", teams.Index).Name("teams.index")
	writing.Post("/teams", teams.Store).Name("teams.store")

	reading.Prefix("/teams/{team:slug}").Name("teams.").Group(func(route *routing.Router) {
		route.Get("/", teams.Show).Name("show")
		route.Get("/members", members.Index).Name("members.index")
		route.Singleton("service-level", routing.Singleton{Show: servicelevels.Show})
	})
	writing.Prefix("/teams/{team:slug}").Name("teams.").Group(func(route *routing.Router) {
		route.Patch("/", teams.Update).Name("update")
		route.Post("/members", members.Store).Name("members.store")
		route.Delete("/members/{user}", members.Destroy).Name("members.destroy")
		route.Singleton("service-level", routing.Singleton{Update: servicelevels.Update})
	})

	// What was said on tickets, and their tags, belong to the tickets.
	tickets := route.Middleware(auth.RequireAnyScope("tickets:read", "tickets:write"))
	tickets.Get("/teams/{team:slug}/comments", teams.Comments).Name("teams.comments")
	tickets.Resource("tags", routing.Resource{Index: tags.Index})
	route.Middleware(auth.RequireScopes("tickets:write")).
		Resource("tags", routing.Resource{Store: tags.Store, Destroy: tags.Destroy})
}

func administration(route *routing.Router) {
	hooks := webhooks.New(3, func(r *web.Request) *delivery.Sender {
		return services.From(r).Delivery
	})
	managing := route.Middleware(auth.RequireAnyScope("webhooks:manage", "admin"))
	managing.Resource("webhooks", routing.Resource{
		Index:   hooks.Index,
		Store:   hooks.Store,
		Update:  hooks.Update,
		Destroy: hooks.Destroy,
	})
	managing.Post("/webhooks/{webhook}/deliveries", hooks.Test).Name("webhooks.deliveries.store").
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("deliveries"))

	admin := route.Prefix("/admin").Name("admin.").Middleware(accounts.Admin{}, auth.RequireScopes("admin"))
	admin.Get("/users", users.Index).Name("users.index")
	admin.Put("/users/{user}/role", users.ChangeRole).Name("users.role")
	admin.Post("/users/{user}/suspension", users.Suspend).Name("users.suspend")
	for _, report := range []struct {
		name  string
		serve web.Handler
	}{
		{"volume", reports.Volume},
		{"workload", reports.Workload},
		{"satisfaction", reports.Satisfaction},
	} {
		admin.Get("/reports/"+report.name, report.serve).Name("reports." + report.name)
	}
}
