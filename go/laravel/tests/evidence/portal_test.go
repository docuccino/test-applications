package evidence_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
)

// secured gives a customer a second factor, and returns the code of the moment.
func secured(t *testing.T, client *laraveltest.Client, email string) auth.TwoFactorCredentials {
	t.Helper()
	credentials, err := auth.GenerateTwoFactorCredentials(client.Context())
	must(t, err)
	client.Create(factories.User, asCustomer, named("Two Factor", email), func(user *models.User) {
		user.TwoFactor = new(crypt.NewEncrypted(credentials))
	})

	return credentials
}

func deviceTokens(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	customer := client.Create(factories.User, asCustomer, named("Kim Vale", "mem@example.com"))
	credentials := secured(t, client, "two@example.com")

	store := r.on("POST", "/api/v2/tokens")
	least := object{"email": "mem@example.com", "password": "password", "device_name": "phone"}
	made := store.ok("least", client, 201, "/api/v2/tokens", least)
	store.send("with scopes", client, 201, "/api/v2/tokens", with(least, object{"scopes": []string{"devices:write", "loans"}}))
	store.send("wrong password", client, 422, "/api/v2/tokens", with(least, object{"password": "nope"}))
	store.send("needs a code", client, 200, "/api/v2/tokens", with(least, object{"email": "two@example.com"}))
	store.send("with a code", client, 201, "/api/v2/tokens", with(least, object{"email": "two@example.com", "code": credentials.CurrentCode(client.Context())}))
	store.send("wrong code", client, 422, "/api/v2/tokens", with(least, object{"email": "two@example.com", "code": "000000"}))
	for range 5 {
		client.PostJSON("/api/v2/tokens", with(least, object{"email": "two@example.com", "code": "000000"}))
	}
	store.send("too many codes", client, 429, "/api/v2/tokens", with(least, object{"email": "two@example.com", "code": "000000"}))
	store.send("unknown scope", client, 422, "/api/v2/tokens", with(least, object{"scopes": []string{"everything"}}))
	store.send("empty body", client, 422, "/api/v2/tokens", object{})

	phone := client.NewBrowser().WithToken(textAt(made, "token"))
	current := r.on("GET", "/api/v2/tokens/current")
	current.ok("described", phone, 200, "/api/v2/tokens/current", nil)
	current.send("not a token", client.NewBrowser().WithToken("helpdesk_1|nonsense"), 401, "/api/v2/tokens/current", nil)
	current.send("signed in without a token", client.ActingAs(&customer), 404, "/api/v2/tokens/current", nil)

	destroy := r.on("DELETE", "/api/v2/tokens/current")
	destroy.send("signed in without a token", client.ActingAs(&customer), 401, "/api/v2/tokens/current", nil)
	destroy.ok("revoked", phone, 204, "/api/v2/tokens/current", nil)
	current.send("after it was revoked", phone, 401, "/api/v2/tokens/current", nil)
	client.TravelTo(opening.AddDate(0, 0, 31))
	current.send("expired", client.NewBrowser().WithToken(textAt(made, "token")), 401, "/api/v2/tokens/current", nil)
	store.send("an address with capitals", client, 201, "/api/v2/tokens", with(least, object{"email": "MEM@example.com"}))
	store.send("no scopes at all", client, 201, "/api/v2/tokens", with(least, object{"scopes": []string{}}))

	// Every way to sign in counts the guesses for an address together.
	for range 3 {
		client.PostJSON("/api/v2/tokens", with(least, object{"password": "nope"}))
	}
	store.send("too many guesses", client, 429, "/api/v2/tokens", least)
	r.on("POST", "/api/tokens").send("too many guesses", client, 429, "/api/tokens", object{"email": "mem@example.com", "password": "password", "device": "laptop"})
	r.on("POST", "/auth/session").send("too many guesses for a token", client.NewBrowser(), 429, "/auth/session", object{"email": "mem@example.com", "password": "password"})
}

func sessions(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	customer := client.Create(factories.User, asCustomer, named("Kim Vale", "mem@example.com"))
	credentials := secured(t, client, "two@example.com")
	in := client.ActingAs(&customer)

	r.on("GET", "/csrf-cookie").ok("cookie", client.NewBrowser(), 204, "/csrf-cookie", nil)

	store := r.on("POST", "/auth/session")
	least := object{"email": "MEM@example.com", "password": "password"}
	store.ok("least", client.NewBrowser(), 200, "/auth/session", least)
	store.send("remembered", client.NewBrowser(), 200, "/auth/session", with(least, object{"remember": true}))
	store.send("from a page of another site", client.NewBrowser().WithHeader("Sec-Fetch-Site", "cross-site").WithHeader("Origin", "https://evil.example.com"), 403, "/auth/session", least)
	store.send("empty body", client.NewBrowser(), 422, "/auth/session", object{})
	store.send("wrong password", client.NewBrowser(), 422, "/auth/session", with(least, object{"password": "nope"}))
	for range 2 {
		client.NewBrowser().PostJSON("/auth/session", with(least, object{"password": "nope"}))
	}
	store.send("too many attempts", client.NewBrowser(), 429, "/auth/session", with(least, object{"password": "nope"}))

	r.on("GET", "/auth/two-factor-challenge").ok("what to send", client, 200, "/auth/two-factor-challenge", nil)
	browser := client.NewBrowser()
	store.send("needs a second factor", browser, 200, "/auth/session", with(least, object{"email": "two@example.com"}))
	challenge := r.on("POST", "/auth/two-factor-challenge")
	challenge.send("wrong code", browser, 422, "/auth/two-factor-challenge", object{"code": "000000"})
	challenge.ok("right code", browser, 200, "/auth/two-factor-challenge", object{"code": credentials.CurrentCode(client.Context())})
	challenge.send("no login before it", client.NewBrowser(), 401, "/auth/two-factor-challenge", object{"code": "000000"})

	confirm := r.on("POST", "/auth/confirm-password")
	confirm.ok("right", in, 204, "/auth/confirm-password", object{"password": "password"})
	confirm.send("wrong", in, 422, "/auth/confirm-password", object{"password": "nope"})
	confirm.raw("not JSON", in, 400, "/auth/confirm-password", "application/json", "{")
	confirm.raw("a form", in, 400, "/auth/confirm-password", "application/x-www-form-urlencoded", "password=password")

	r.on("DELETE", "/auth/session").ok("signed out", in, 204, "/auth/session", nil)

	suspended := client.Create(factories.User, asCustomer, func(user *models.User) { user.SuspendedAt = new(client.Now()) })
	confirm.send("suspended", client.ActingAs(&suspended), 403, "/auth/confirm-password", object{"password": "password"})

	// Another address does not give more guesses to who tried many.
	r.on("POST", "/auth/session").send("too many guesses from one network", tried(client, 30), 429, "/auth/session", object{"email": "new@example.com", "password": "nope"})
}

// tried is a browser that tried a password on this many addresses.
func tried(client *laraveltest.Client, addresses int) *laraveltest.Client {
	browser := client.NewBrowser().WithIP("198.51.100.7")
	for i := range addresses {
		browser.PostJSON("/auth/session", object{"email": fmt.Sprintf("nobody%d@example.com", i), "password": "nope"})
	}

	return browser
}

func customersOnly(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	customer := client.Create(factories.User, asCustomer, named("Kim Vale", "mem@example.com"))
	unverified := client.Create(factories.User.State(factories.Unverified))
	client.Travel(time.Hour)

	community := r.on("GET", "/api/v2/community")
	community.ok("verified", client.ActingAs(&customer), 200, "/api/v2/community", nil)
	community.send("not verified", client.ActingAs(&unverified), 403, "/api/v2/community", nil)
	recent := client.Create(factories.User, asCustomer)
	community.send("joined just now", client.ActingAs(&recent), 404, "/api/v2/community", nil)

	card := r.on("GET", "/api/v2/card")
	card.guards(client.ActingAs(&customer), "/api/v2/card", nil)
	card.send("with a token, which cannot confirm", client.WithToken(personal(t, client, &customer, "account")), 423, "/api/v2/card", nil)
	browser := client.NewBrowser()
	browser.PostJSON("/auth/session", object{"email": "mem@example.com", "password": "password"}).AssertOK()
	browser.PostJSON("/auth/confirm-password", object{"password": "password"})
	card.ok("just confirmed", browser, 200, "/api/v2/card", nil)
	for range 4 {
		client.Travel(time.Hour)
		browser.GetJSON("/api/v2/community").AssertOK()
	}
	card.send("confirmed too long ago", browser, 423, "/api/v2/card", nil)
}

func loans(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	_, devices := stock(t, client)
	in := technician(t, client)
	customer := client.Create(factories.User, asCustomer)

	store := r.on("POST", "/api/v2/loans")
	least := object{
		"device_id": devices[2].ID.String(), "borrower": "Garden Centre", "contact": "garden@example.com", "courier_code": "VAN12", "box_number": "120045",
		"starts_on": "2026-12-01", "due_on": "2027-03-01", "insurance": 240000, "terms": true, "resale": false, "handling": []string{"padded"},
	}
	made := store.ok("least", in, 303, "/api/v2/loans", least)
	store.send("every field", in, 303, "/api/v2/loans", with(least, object{
		"device_id": devices[4].ID.String(), "seal": "12340", "inspect_on": "2026-12-01", "excess": 500, "handling": []string{"padded", "upright"},
	}))
	store.send("in use", in, 422, "/api/v2/loans", with(least, object{"device_id": devices[0].ID.String()}))
	store.send("nothing right", in, 422, "/api/v2/loans", object{
		"device_id": "1", "borrower": "Private", "contact": "Someone@mail.example.com", "courier_code": "ups-1", "box_number": "012",
		"seal": "123", "starts_on": "2026-11-30", "due_on": "2026-11-30", "inspect_on": "soon", "insurance": 12, "excess": 150,
		"terms": false, "resale": true, "handling": []string{"fold"},
	})
	store.send("too far ahead", in, 422, "/api/v2/loans", with(least, object{"due_on": "2028-01-01"}))
	store.send("empty body", in, 422, "/api/v2/loans", object{})
	store.send("not a technician", client.ActingAs(&customer), 403, "/api/v2/loans", least)
	store.send("on loan already", in, 409, "/api/v2/loans", with(least, object{"borrower": "Flower Shop", "starts_on": "2027-03-01", "due_on": "2027-04-01"}))

	show := r.on("GET", "/api/v2/loans/{loan}")
	location, err := url.Parse(made.Header.Get("Location"))
	must(t, err)
	show.ok("found", in, 200, location.Path, nil)
	show.send("missing", in, 404, "/api/v2/loans/99", nil)
}

func attendance(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	planned, _ := program(t, client)
	made := slot(client, planned[0], opening.AddDate(0, 0, 1), 10)
	for _, seats := range []int{4, 1} {
		client.Create(factories.Booking, func(b *models.Booking) { b.SlotID, b.Seats = made.ID, seats })
	}
	client.Create(factories.Booking, func(b *models.Booking) { b.SlotID, b.Seats, b.Status = made.ID, 3, models.BookingCancelled })
	in := technician(t, client)
	customer := client.Create(factories.User, asCustomer)

	list := r.on("GET", "/api/v2/attendance")
	list.ok("counted", in, 200, "/api/v2/attendance", nil)
	list.send("not a technician", client.ActingAs(&customer), 402, "/api/v2/attendance", nil)
	list.send("past the end", in, 200, "/api/v2/attendance?page=2", nil)
	r.on("GET", "/api/v2/attendance/forecast").ok("in time", in, 200, "/api/v2/attendance/forecast", nil)
	r.on("POST", "/api/framework/attendance/rebuild").ok("in time", in, 200, "/api/framework/attendance/rebuild", nil)

	slow := helpdesk(t, r, map[string]string{"REPORT_DELAY": "5s"})
	in = technician(t, slow)
	r.on("GET", "/api/v2/attendance/forecast").send("the reporting service is slow", in, 504, "/api/v2/attendance/forecast", nil)
	r.on("POST", "/api/framework/attendance/rebuild").send("longer than the route allows", in, 503, "/api/framework/attendance/rebuild", nil)
}

func unmatched(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	r.on("GET", "/api/v2/{fallback...}").send("fallback of the version", client, 404, "/api/v2/nothing/here", nil)
	r.on("GET", "/api/{fallback...}").send("fallback of the API", client, 404, "/api/v3", nil)
	r.on("POST", "/api/v2/{fallback...}").send("fallback answers only reading", client, 404, "/api/v2/nothing", object{})
	r.on("GET", "/api/{fallback...}").send("no such path, under legacy", client, 200, "/api/legacy/nothing", nil)
	r.on("PATCH", "/api/credits/{credit}").send("method not allowed", client, 405, "/api/credits/1", object{})
	r.on("GET", "/{fallback...}").send("fallback outside the API", client, 404, "/nothing", nil)
	r.on("DELETE", "/api/v2/hours").send("method not allowed", client, 405, "/api/v2/hours", nil)
}

func registrations(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	client.Create(factories.User, asCustomer, named("Kim Vale", "mem@example.com"))

	store := r.on("POST", "/api/v2/registrations")
	least := object{
		"name": "New Member", "email": "New@example.com", "password": "Correct-Horse-9", "handle": "newby",
		"born_on": "1990-05-17", "plan": "personal",
	}
	store.ok("least", client, 201, "/api/v2/registrations", least)
	store.send("every field", client, 201, "/api/v2/registrations", with(least, object{
		"email": "shared@example.com", "plan": "shared", "colleague": "Robin Vale", "interests": []string{"phones", "routers", "printers"},
	}))
	store.send("nothing right", client, 422, "/api/v2/registrations", object{
		"name": strings.Repeat("x", 81), "email": "mem@example.com", "password": "short", "handle": "Admin", "born_on": "2026-12-01",
		"plan": "personal", "colleague": "Somebody", "interests": []string{"a1", "", "b", "c"},
	})
	store.send("shared with nobody", client, 422, "/api/v2/registrations", with(least, object{"email": "one@example.com", "plan": "shared", "handle": "x_y"}))
	store.send("empty body", client, 422, "/api/v2/registrations", object{})
	store.send("a password with a zero byte", client, 422, "/api/v2/registrations", with(least, object{"email": "zero@example.com", "password": "Correct-\x00Horse-9"}))
}
