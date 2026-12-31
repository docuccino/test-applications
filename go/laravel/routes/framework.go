package routes

import (
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/feature"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/slack"
	"go.laravel.com/web"

	"app/accounts"
	"app/features"
	"app/handlers/attendance"
	"app/handlers/framework/coursedevices"
	"app/handlers/framework/coursetopics"
	"app/handlers/framework/guides"
	"app/handlers/framework/makers"
	"app/handlers/framework/makersearch"
	"app/handlers/framework/pickups"
	"app/handlers/framework/questions"
	"app/handlers/framework/repairs"
	"app/handlers/framework/screens"
	"app/handlers/framework/socialsessions"
	"app/handlers/framework/transcripts"
	"app/handlers/framework/uploads"
	"app/handlers/hours"
	"app/handlers/registrations"
	"app/integrations"
)

// framework holds the routes that show what Laravel for Go does its own way.
// An application in another framework has routes of its own under
// /api/framework, and need not have these.
func framework(route *routing.Router) {
	reading := deviceReaders(route)
	reading.Get("/makers", makers.Index).Name("makers.index")
	reading.Get("/makers/{maker}", makers.Show).Name("makers.show").Where("maker", routing.Number)
	reading.Get("/makers/{maker}/deployed", makers.Devices).Name("makers.deployed").Middleware(middleware.CacheHeaders{
		Private: true, MaxAge: 10 * time.Minute, ETag: true,
	})
	reading.Get("/search/makers", makersearch.Index).Name("makers.search")

	writing := deviceWriters(route)
	writing.Put("/courses/{course:slug}/devices", coursedevices.Update).Name("courses.devices")
	writing.Post("/courses/{course:slug}/topics/toggle", coursetopics.Toggle).Name("courses.topics")
	writing.Post("/uploads", uploads.Store).Name("uploads.store")
	writing.Post("/devices/{device}/pickups", pickups.Store).Name("devices.pickups.store")

	// Laravel ends the work itself when a route takes longer than its timeout.
	writing.Post("/attendance/rebuild", attendance.Rebuild).Name("attendance.rebuild").Timeout(60 * time.Millisecond)

	open := route.Middleware(accounts.Optional{})
	voice := open.Middleware(middleware.RequireFeature(features.VoiceGuides))
	voice.Get("/guides/{path...}", guides.Show).Name("guides.show")
	voice.Get("/transcripts/{language}", transcripts.Show).Name("transcripts.show").Where("language", routing.Alpha)
	open.Get("/beta", hours.Index).Name("beta").Middleware(
		middleware.RequireFeature(features.PassLayout).For(func(*web.Request) (feature.Global, error) {
			return feature.Global{}, nil
		}),
	)

	open.Precognitive().Post("/registrations", registrations.Store).Name("registrations.store").
		Middleware(middleware.ThrottlePerMinute(30).WithBucket("registrations"))

	asking := route.Middleware(auth.Authenticate{}, accounts.Active{}, auth.RequireScopes("questions"),
		middleware.ThrottlePerMinute(20).WithBucket("questions"))
	asking.Post("/questions", questions.Store).Name("questions.store")
	asking.Post("/questions/stream", questions.Stream).Name("questions.stream")
	asking.Post("/questions/vercel", questions.Vercel).Name("questions.vercel")
	asking.Post("/questions/agui", questions.AGUI).Name("questions.agui")
	asking.Post("/questions/suggestions", questions.Suggest).Name("questions.suggest")

	repairing := writing.Middleware(middleware.ThrottlePerMinute(20).WithBucket("questions"))
	repairing.Post("/repairs", repairs.Store).Name("repairs.store")
	repairing.Post("/repairs/decisions", repairs.Decide).Name("repairs.decide")

	screenRoutes(route.Prefix("/screens").Name("screens."))
	open.Handle("POST /slack/interactions", slack.Interactions{}).Name("slack").Middleware(integrations.RequireSlack{})
}

func screenRoutes(route *routing.Router) {
	route.Middleware(auth.Via(screens.Guard).Or(screens.ByQuery)).Get("/me", screens.Me).Name("me")
	route.Middleware(auth.Via(screens.Guard).Optional()).Get("/greeting", screens.Greeting).Name("greeting")
	open := route.Middleware(accounts.Optional{})
	open.Get("/firmware", web.WrapHandler(screens.Firmware{Version: "4.2.0"})).Name("firmware")
	open.Any("/mirror", screens.Mirror).Name("mirror").Limits(web.Limits{Body: 64})

	known := route.Middleware(auth.Via(screens.Guard))
	known.Match([]string{http.MethodPut, http.MethodPost}, "/{screen}/heartbeat", screens.Heartbeat).Name("heartbeat").
		Where("screen", routing.AlphaNumeric)
	known.Handle("POST /checksum", http.HandlerFunc(screens.Checksum)).Name("checksum")
}

// frameworkWeb is the part of it that needs a session.
func frameworkWeb(route *routing.Router) {
	social := route.Prefix("/auth/{provider}").JSON().Name("social.").
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("social"))
	social.Get("/redirect", socialsessions.Redirect).Name("redirect")
	social.Get("/callback", socialsessions.Callback).Name("callback")
}
