package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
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
	route.Get("/csrf-cookie", func(*web.Request) *web.Response {
		return web.NoContent()
	})

	signin := route.Prefix("/auth").JSON()
	signin.Post("/session", sessions.Store).Name("sessions.store")
	signin.Get("/two-factor-challenge", func(*web.Request) *web.Response {
		return web.JSON(map[string]any{"field": "code", "digits": 6})
	}).Name("two-factor.challenge")
	signin.Post("/two-factor-challenge", sessions.Challenge)
	signin.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Delete("/session", sessions.Destroy)
		route.Post("/confirm-password", sessions.Confirm).Middleware(passwordGuesses)

		secure := route.Middleware(auth.RequirePassword{})
		secure.Post("/two-factor", twofactor.Store)
		secure.Post("/two-factor/confirm", twofactor.Confirm)
		secure.Delete("/two-factor", twofactor.Destroy)
	})

	forgotten := route.Prefix("/passwords").JSON()
	forgotten.Post("/links", passwords.Forgot).
		Middleware(middleware.ThrottlePerMinute(5).WithBucket("password-links"))
	forgotten.Get("/reset/{token}", passwords.Check).Name("password.reset").
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("passwords"))
	forgotten.Post("/reset", passwords.Reset).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("passwords"))

	signin.Prefix("/email").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/verify", verifications.Notice).Name("verification.notice")
		route.Post("/verification-notification", verifications.Store).
			Middleware(middleware.ThrottlePerMinute(3).WithBucket("verification-resend"))
		route.Get("/verify/{id}/{hash}", verifications.Show).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))
	})

	route.View("/plans", "pages.plans", nil).Name("plans")
	route.Get("/help/{article}", pages.Article).Name("help.article")
	route.View("/contact", "pages.contact", nil).Name("contact")
	route.Post("/contact", pages.Contact).Name("contact.store").
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("contact"))
	route.View("/login", "pages.login", nil).Name("login")
	route.Post("/login", sessions.StoreInBrowser).Name("login.store").Middleware(passwordGuesses)
	route.Get("/account", pages.Account).Name("account").Middleware(auth.Authenticate{}, accounts.Active{})
	route.PermanentRedirect("/pricing", "/plans")

	frameworkWeb(route)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
