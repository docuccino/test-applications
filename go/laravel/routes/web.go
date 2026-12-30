package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/accounts"
	"app/handlers/pages"
	"app/handlers/passwords"
	"app/handlers/sessions"
	"app/handlers/twofactor"
	"app/handlers/verifications"
)

// Web holds what needs a session: signing in with a cookie, and a few pages.
func Web(route *routing.Router, cfg *config.Config) {
	open := route.Middleware(accounts.Optional{})
	open.Get("/csrf-cookie", func(*web.Request) *web.Response {
		return web.NoContent()
	})

	signin := route.Prefix("/auth").JSON()
	signin.Post("/session", sessions.Store).Name("sessions.store")
	signin.Get("/two-factor-challenge", func(*web.Request) *web.Response {
		return web.JSON(map[string]any{"field": "code", "digits": 6})
	}).Name("two-factor.challenge")
	signin.Post("/two-factor-challenge", sessions.Challenge)
	signin.Delete("/session", sessions.Destroy).Middleware(auth.Authenticate{})
	signin.Middleware(auth.Authenticate{}, accounts.Active{}).Group(func(route *routing.Router) {
		route.Post("/confirm-password", sessions.Confirm).Middleware(passwordGuesses)

		secure := route.Middleware(auth.RequirePassword{})
		secure.Post("/two-factor", twofactor.Store)
		secure.Post("/two-factor/confirm", twofactor.Confirm)
		secure.Put("/two-factor/recovery-codes", twofactor.ReplaceRecoveryCodes)
		secure.Delete("/two-factor", twofactor.Destroy)
	})

	forgotten := open.Prefix("/passwords").JSON()
	forgotten.Post("/links", passwords.Forgot).
		Middleware(middleware.ThrottlePerMinute(5).WithBucket("password-links"))
	forgotten.Get("/reset/{token}", passwords.Check).Name("password.reset").
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("passwords"))
	forgotten.Post("/reset", passwords.Reset).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("passwords"))

	signin.Prefix("/email").Middleware(auth.Authenticate{}, accounts.Active{}).Group(func(route *routing.Router) {
		route.Get("/verify", verifications.Notice).Name("verification.notice")
		// A limit fills up again all the time. The slower one here gives ten
		// mails in a row, and then one every two and a half hours.
		route.Post("/verification-notification", verifications.Store).
			Middleware(middleware.ThrottlePerMinute(3).WithLimits(rate.PerDay(10)).WithBucket("verification-resend"))
		route.Get("/verify/{id}/{hash}", verifications.Show).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))
	})

	open.View("/plans", "pages.plans", nil).Name("plans")
	open.Get("/help/{article}", pages.Article).Name("help.article")
	open.View("/contact", "pages.contact", nil).Name("contact")
	open.Post("/contact", pages.Contact).Name("contact.store").
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("contact"))
	guests := route.Middleware(accounts.Leave{}, auth.RedirectIfAuthenticated{})
	guests.View("/login", "pages.login", nil).Name("login")
	guests.Post("/login", sessions.StoreInBrowser).Name("login.store").Middleware(passwordGuesses)
	// Laravel sends people who are signed in already to the route with this name.
	route.Get("/account", pages.Account).Name("home").Middleware(auth.Authenticate{}, accounts.Active{})
	open.PermanentRedirect("/pricing", "/plans")

	frameworkWeb(route)

	open.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
