package routes

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/lang"
	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/accounts"
	"app/features"
	"app/handlers/attendance"
	"app/handlers/bookings"
	"app/handlers/calendars"
	"app/handlers/carrier"
	"app/handlers/courses"
	"app/handlers/deviceexports"
	"app/handlers/devicephotos"
	"app/handlers/devices"
	"app/handlers/devicetokens"
	"app/handlers/feedback"
	"app/handlers/hours"
	"app/handlers/inspections"
	"app/handlers/languages"
	"app/handlers/live"
	"app/handlers/loans"
	"app/handlers/partners"
	"app/handlers/preferences"
	"app/handlers/rates"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/storerooms"
	"app/handlers/topics"
	"app/integrations"
	"app/problems"
	"app/versions"
)

// portal is the part of the API with versions, for customers and for the
// people who look after the devices.
func portal(route *routing.Router) {
	old := versions.Deprecated{
		Since:     time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC),
		Sunset:    time.Date(2027, time.June, 1, 0, 0, 0, 0, time.UTC),
		Successor: "/api/v2/devices",
	}
	route.Prefix("/v1").Name("v1.").Middleware(old).Group(func(route *routing.Router) {
		reading := deviceReaders(route)
		reading.Get("/devices", devices.Cards).Name("devices.index")
		reading.Get("/devices/{serial}", devices.ShowCard).Name("devices.show")
		open := route.Middleware(accounts.Optional{})
		open.PermanentRedirect("/routers", "/api/v2/devices?kind=router")
		open.Redirect("/courses/{year}", "/api/v2/calendar/{year}")
	})

	route.Prefix("/v2").
		Name("v2.").
		Middleware(web.MiddlewareFunc(versions.Localized), versions.Pinned(versions.Latest)).
		Group(func(route *routing.Router) {
			deviceRoutes(route)
			trainingRoutes(route)
			streams(route)
			customerAccounts(route)
			lending(route)

			route.Middleware(accounts.Optional{}).Fallback(func(r *web.Request) *web.Response {
				return web.JSON(map[string]string{
					"message": lang.Get(r, "There is nothing at :path", "path", strings.ToValidUTF8(r.URL.Path, "\uFFFD")),
					"docs":    r.Root() + "/docs/v2",
				}).WithStatus(http.StatusNotFound)
			})
		})
}

func deviceReaders(route *routing.Router) *routing.Router {
	return route.Middleware(auth.Authenticate{}, accounts.Active{}, accounts.Staff{}, auth.RequireAnyScope("devices:read", "devices:write"))
}

func deviceWriters(route *routing.Router) *routing.Router {
	return route.Middleware(auth.Authenticate{}, accounts.Active{}, accounts.Technician{}, auth.RequireScopes("devices:write"))
}

func deviceRoutes(route *routing.Router) {
	reading := deviceReaders(route)
	reading.Get("/devices", devices.Index).Name("devices.index")
	reading.Get("/devices/{device}", devices.Show).Name("devices.show").Where("device", routing.UUID)
	reading.Post("/devices/lookup", devices.Lookup).Name("devices.lookup")
	open := route.Middleware(accounts.Optional{})
	open.Options("/devices", func(*web.Request) *web.Response {
		return web.NoContent().WithHeader("Allow", "GET, HEAD, OPTIONS, POST").WithHeader("Accept-Post", "application/json")
	})
	reading.Get("/devices/export", deviceexports.Show).Name("devices.export").
		Middleware(versions.AcceptOnly("application/json", "text/csv"))
	reading.Get("/devices/{device}/photo", devicephotos.Show).Name("devices.photo")
	reading.Get("/devices/{device}/photo/original", devicephotos.Download).Name("devices.photo.original")
	reading.Get("/storerooms", storerooms.Index).Name("storerooms.index")
	reading.Get("/storerooms/{storeroom}", storerooms.Show).Name("storerooms.show").Where("storeroom", routing.ULID)
	reading.Get("/topics/{topic}", topics.Show).Name("topics.show")
	open.Get("/floors/{floor}", devicephotos.Plan).Name("floors.show").Where("floor", routing.Number)

	writing := deviceWriters(route)
	writing.Resource("devices", routing.Resource{Store: devices.Store, Update: devices.Update, Destroy: devices.Destroy})
	writing.Post("/devices/{device}/inspections", inspections.Store).Name("devices.inspections.store").
		Limits(web.Limits{Body: 4 << 10, Fields: 60})
	writing.Post("/devices/{device}/photo", devicephotos.Store).Name("devices.photo.store").
		Limits(web.Limits{Uploads: 256 << 10, Files: 4})
	writing.Put("/storerooms/{storeroom}/sensor", storerooms.ReplaceSensor).Name("storerooms.sensor")
	writing.Patch("/storerooms/{storeroom}/settings", storerooms.Configure).Name("storerooms.settings")
	writing.Post("/courses/{course:slug}/renumber", courses.Renumber).Name("courses.renumber")
}

func trainingRoutes(route *routing.Router) {
	open := route.Middleware(accounts.Optional{})
	open.Get("/courses", courses.Index).Name("courses.index")
	open.Get("/courses/{course:slug}", courses.Show).Name("courses.show")
	open.Get("/courses/{course:slug}/flyer", courses.Flyer).Name("courses.flyer").
		Without(web.MiddlewareFunc(versions.Localized))
	open.Get("/calendar/{year?}/{month?}", calendars.Show).Name("calendar").
		Where("year", routing.Matches(`20[0-9]{2}`)).
		Where("month", routing.Number)
	open.Get("/hours", hours.Index).Name("hours").
		Middleware(middleware.CacheHeaders{Private: true, NoCache: true, MustRevalidate: true})
	open.Get("/languages", languages.Index).Name("languages.index")
	open.Get("/languages/feed", languages.Feed).Name("languages.feed")
	open.Get("/carrier", carrier.Show).Name("carrier").
		Middleware(middleware.ThrottlePerMinute(30).WithBucket("carrier"))
	open.Post("/feedback", feedback.Store).Name("feedback.store").
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("feedback"))

	open.Singleton("preferences", routing.Singleton{
		Show: preferences.Show, Update: preferences.Update, Destroy: preferences.Destroy,
	})

	open.Post("/bookings", bookings.Store).Name("bookings.store").
		Middleware(middleware.ThrottlePerMinute(8).WithBucket("bookings"))
	open.Get("/bookings/{booking}", bookings.Show).Name("bookings.show").
		Middleware(middleware.ValidateSignature{Ignore: []string{"utm_source"}})
	open.Get("/bookings/{booking}/pass", bookings.Pass).Name("bookings.pass").
		Middleware(middleware.ValidateSignature{})
	route.Post("/bookings/{booking}/links", bookings.Links).Name("bookings.links").
		Middleware(auth.Authenticate{}, accounts.Active{}, auth.RequireScopes("bookings"))
	// Deliberate: everybody who is signed in shares this limit, so that a document
	// has one that is not for each caller. One customer can still use it up for the
	// others. A real application limits each customer too.
	route.Post("/slots/{slot}/hold", bookings.Hold).Name("slots.hold").
		Middleware(auth.Authenticate{}, accounts.Active{}, auth.RequireScopes("bookings"),
			middleware.Throttle{Limit: rate.PerMinute(2), Bucket: "holds", Global: true})
}

func streams(route *routing.Router) {
	events := versions.AcceptOnly("text/event-stream")
	open := route.Middleware(accounts.Optional{})
	open.Get("/live/slots", live.Slots).Name("live.slots").Middleware(events)
	open.Get("/live/announcements", live.Announcements).Name("live.announcements").Middleware(events)
	deviceReaders(route).Get("/live/storerooms/{storeroom}/climate", live.Climate).Name("live.climate").Middleware(events)
}

func customerAccounts(route *routing.Router) {
	open := route.Middleware(accounts.Optional{})
	open.Post("/tokens", devicetokens.Store).Name("tokens.store").
		Middleware(middleware.ThrottlePerMinute(20).WithBucket("tokens"))
	open.Post("/registrations", registrations.Store).Name("registrations.store").
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("registrations"))

	mine := route.Middleware(auth.Authenticate{}, accounts.Active{})
	mine.Get("/tokens/current", devicetokens.Current).Name("tokens.current")
	mine.Delete("/tokens/current", devicetokens.Destroy).Name("tokens.revoke")
	mine.Get("/community", registrations.Community).Name("community").
		Middleware(auth.RequireScopes("account"), auth.RequireVerifiedEmail{})
	mine.Get("/card", sessions.Card).Name("card").
		Middleware(auth.RequireScopes("account"), accounts.Confirmable{}, auth.RequirePassword{})
}

func lending(route *routing.Router) {
	desk := route.Middleware(
		auth.Authenticate{},
		accounts.Active{},
		auth.RequireScopes("loans"),
		middleware.RequireFeature(features.LoanDesk).Otherwise(func(r *web.Request) *web.Response {
			return web.JSON(map[string]string{"message": lang.Get(r, "The loan desk is not open to you.")}).WithStatus(http.StatusForbidden)
		}),
	)
	desk.Resource("loans", routing.Resource{Store: loans.Store, Show: loans.Show})

	reports := route.Prefix("/attendance").Name("attendance.").
		Middleware(auth.Authenticate{}, accounts.Active{}, auth.RequireScopes("bookings"), middleware.CacheHeaders{NoStore: true})
	reports.Get("/", attendance.Index).Name("index")
	reports.Get("/forecast", attendance.Forecast).Name("forecast").Middleware(accounts.Technician{})
}

// partnerRoutes lets each partner see its own things, on a domain of its own.
func partnerRoutes(route *routing.Router) {
	known := route.Middleware(integrations.RequirePartner{})

	enveloped := known.Middleware(web.MiddlewareFunc(versions.Enveloped))
	enveloped.Get("/hello", partners.Hello).Name("hello")
	enveloped.Get("/devices/{device}", partners.Device).Name("devices.show")

	reported := known.Middleware(web.MiddlewareFunc(problems.Envelope))
	reported.Get("/credits/{credit}", partners.Credit).Name("credits.show").Where("credit", routing.Number)
	reported.Delete("/credits/{credit}", partners.CloseCredit).Name("credits.destroy").Where("credit", routing.Number)
	reported.Get("/rates/{currency}", rates.Show).Name("rates.show")
}
