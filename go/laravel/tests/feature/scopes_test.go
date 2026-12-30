package feature_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"app/tests"
)

// needNoScope are the routes that no scope guards, by the reason.
var needNoScope = map[string][]string{
	"it is for everybody": {
		"GET /up", "GET /api/version", "GET /api/ping", "GET /api/status", "GET /api/status/{component}",
		"GET /api/articles", "GET /api/articles/{article}", "GET /api/articles/{article}/cover", "POST /api/articles/{article}/votes",
		"GET /api/categories", "GET /api/categories/{category}/articles", "GET /api/rates/{currency}",
		"ANY /api/v1/routers", "ANY /api/v1/courses/{year}", "OPTIONS /api/v2/devices", "GET /api/v2/floors/{floor}",
		"GET /api/v2/courses", "GET /api/v2/courses/{course:slug}", "GET /api/v2/courses/{course:slug}/flyer",
		"GET /api/v2/calendar/{year?}/{month?}", "GET /api/v2/hours", "GET /api/v2/languages", "GET /api/v2/languages/feed",
		"GET /api/v2/carrier", "POST /api/v2/feedback", "POST /api/v2/bookings",
		"GET /api/v2/live/slots", "GET /api/v2/live/announcements",
		"POST /api/v2/registrations", "POST /api/framework/registrations",
		"GET /api/framework/guides/{path...}", "GET /api/framework/transcripts/{language}", "GET /api/framework/beta",
		"GET /api/framework/screens/firmware", "GET /api/framework/screens/greeting", "ANY /api/framework/screens/mirror",
		"GET /storage/{path...}", "PUT /storage/{path...}",
		"GET /{fallback...}", "GET /api/{fallback...}", "GET /api/v2/{fallback...}",
	},
	"it only touches a cookie of the caller": {
		"GET /api/v2/preferences", "PUT /api/v2/preferences", "PATCH /api/v2/preferences", "DELETE /api/v2/preferences",
	},
	"it asks for the password": {"POST /api/tokens", "POST /api/v2/tokens"},
	"every token may look at itself, and end itself": {
		"GET /api/v2/tokens/current", "DELETE /api/v2/tokens/current",
	},
	"it has a key or a signature of its own": {
		"POST /api/inbound/emails", "POST /api/inbound/payments",
		"POST /api/terminals/{credit}/charges", "GET /api/legacy/credits/{credit}/balance",
		"GET /api/v2/bookings/{booking}", "GET /api/v2/bookings/{booking}/pass",
		"GET /api/partners/hello", "GET /api/partners/devices/{device}", "GET /api/partners/rates/{currency}",
		"GET /api/partners/credits/{credit}", "DELETE /api/partners/credits/{credit}",
		"GET /api/framework/screens/me", "POST /api/framework/screens/checksum",
		"PUT /api/framework/screens/{screen}/heartbeat", "POST /api/framework/screens/{screen}/heartbeat",
		"POST /api/framework/slack/interactions",
		"GET /storage/private/local/{path...}", "PUT /storage/private/local/{path...}",
		"GET /_workflow/resume", "POST /_workflow/resume",
	},
	"it has a session, and takes no tokens": {
		"GET /csrf-cookie", "POST /broadcasting/auth",
		"POST /auth/session", "DELETE /auth/session", "POST /auth/confirm-password",
		"GET /auth/two-factor-challenge", "POST /auth/two-factor-challenge",
		"POST /auth/two-factor", "POST /auth/two-factor/confirm", "DELETE /auth/two-factor",
		"PUT /auth/two-factor/recovery-codes",
		"GET /auth/email/verify", "POST /auth/email/verification-notification", "GET /auth/email/verify/{id}/{hash}",
		"GET /auth/{provider}/redirect", "GET /auth/{provider}/callback",
		"POST /passwords/links", "GET /passwords/reset/{token}", "POST /passwords/reset",
		"GET /plans", "GET /help/{article}", "GET /contact", "POST /contact", "ANY /pricing",
		"GET /login", "POST /login", "GET /account",
	},
}

// signsInOrOut are the routes that change who somebody is. They look at
// SuspendedAt themselves, or need no account. So does routes/channels.go.
var signsInOrOut = []string{
	"POST /auth/session", "DELETE /auth/session", "GET /auth/two-factor-challenge", "POST /auth/two-factor-challenge",
	"GET /auth/{provider}/redirect", "GET /auth/{provider}/callback", "POST /broadcasting/auth",
	// Laravel's own, which only says 404.
	"GET /api/{fallback...}",
}

// A new route has to name its scope, or to be in the list above. It also has to
// refuse those who are suspended, or to treat them as guests.
func TestEveryRouteSaysWhoMayUseIt(t *testing.T) {
	listing := tests.New(t).Command("route:list --json")
	if listing.Err != nil {
		t.Fatal(listing.Err)
	}
	var routes []struct {
		Methods    []string `json:"methods"`
		URI        string   `json:"uri"`
		Middleware []string `json:"middleware"`
	}
	if err := json.Unmarshal([]byte(listing.Stdout), &routes); err != nil {
		t.Fatal(err)
	}

	excused := map[string]bool{}
	for _, paths := range needNoScope {
		for _, path := range paths {
			excused[path] = false
		}
	}
	scoped := 0
	for _, route := range routes {
		methods := route.Methods
		if len(methods) == 0 {
			methods = []string{"ANY"}
		}
		for _, method := range methods {
			if method == "HEAD" {
				continue
			}
			name := method + " " + route.URI
			_, listed := excused[name]
			has := func(part string) bool {
				return slices.ContainsFunc(route.Middleware, func(name string) bool { return strings.Contains(name, part) })
			}
			hasScope := has("requireScopes")
			switch {
			case hasScope && listed:
				t.Errorf("%s has a scope. Take it out of needNoScope.", name)
			case hasScope:
				scoped++
			case !listed:
				t.Errorf("%s needs no scope. Give it one in routes/, or add it to needNoScope under the reason.", name)
			}
			excused[name] = true

			// Below /api/framework/screens a key says who it is, and not the session.
			knows := has("auth.Session") || has("auth.apiGuard") && !has("auth.RequestGuard")
			switch {
			case !knows || slices.Contains(signsInOrOut, name):
			case has("auth.Authenticate") && !has("accounts.Active"):
				t.Errorf("%s takes suspended accounts. Give it accounts.Active in routes/.", name)
			case !has("auth.Authenticate") && !has("accounts.Optional") && !has("accounts.Leave"):
				t.Errorf("%s may treat a suspended account as more than a guest. Give it accounts.Optional in routes/.", name)
			}
		}
	}
	for name, seen := range excused {
		if !seen {
			t.Errorf("There is no route %s. Take it out of needNoScope.", name)
		}
	}
	if scoped < 100 {
		t.Errorf("only %d routes have a scope, so this test no longer sees them", scoped)
	}
}
