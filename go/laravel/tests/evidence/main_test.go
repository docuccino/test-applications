// Package evidence_test records what every route really answers.
package evidence_test

import (
	"fmt"
	"os"
	"testing"
	"testing/cryptotest"
	"testing/synctest"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type object = map[string]any

// opening is the moment every test starts at.
var opening = time.Date(2026, time.December, 1, 9, 30, 0, 0, time.UTC)

// parts are what is recorded, in this order.
var parts = []struct {
	name   string
	record func(*testing.T, *recorder)
}{
	// Shared: any application in this repository answers these.
	{"status", status},
	{"tokens", tokens},
	{"profile", profile},
	{"articles", articles},
	{"categories", categories},
	{"tickets", tickets},
	{"conversation", conversation},
	{"ticket files", ticketFiles},
	{"ticket ratings", ticketRatings},
	{"customers", customers},
	{"invoices", invoices},
	{"credits", credits},
	{"credit charges", creditCharges},
	{"credit statements", creditStatements},
	{"rates", currencyRates},
	{"terminals", terminals},
	{"legacy terminals", legacyTerminals},
	{"teams", teams},
	{"tags", tags},
	{"webhooks", webhooks},
	{"administration", admin},
	{"inbound mail", inbound},
	{"inbound payments", inboundPayments},
	{"first version", firstVersion},
	{"devices read", devicesRead},
	{"devices looked up", devicesLookup},
	{"devices written", devicesWritten},
	{"inspections", inspections},
	{"photographs", photographs},
	{"storerooms and topics", storeroomsAndTopics},
	{"exports", exports},
	{"courses read", coursesRead},
	{"courses renumbered", coursesRenumbered},
	{"customer pages", customerPages},
	{"cookies", cookies},
	{"feedback forms", feedbackForms},
	{"booking", booking},
	{"booking links", bookingLinks},
	{"holds", holds},
	{"live streams", liveStreams},
	{"device tokens", deviceTokens},
	{"registrations", registrations},
	{"customers only", customersOnly},
	{"loans", loans},
	{"attendance", attendance},
	{"partners", partners},
	{"sessions", sessions},
	{"passwords", passwords},
	{"verification", verification},
	{"two factors", twoFactors},
	{"pages", webPages},
	{"unmatched", unmatched},

	// Framework: what Laravel for Go does its own way.
	{"makers", makers},
	{"courses synced", coursesSynced},
	{"uploads", uploads},
	{"files", files},
	{"voice guides", voiceGuides},
	{"beta", beta},
	{"precognition", precognition},
	{"questions", questions},
	{"repairs", repairs},
	{"pickups", pickups},
	{"screens", screens},
	{"slack", slackInteractions},
	{"social sign-in", socialSignIn},
	{"broadcasting", broadcasting},

	// Of both, what is easy to forget.
	{"too many requests", tooMany},
	{"refusals", refusals},
	{"what is hidden", hidden},

	// A new part goes here, at the end. Then no other entry changes.
}

// play records every part.
func (r *recorder) play(t *testing.T) {
	began := time.Now()
	for i, part := range parts {
		t.Log(part.name)
		r.part, r.begins = part.name, began.Add(time.Duration(i)*time.Hour)
		part.record(t, r)
	}
}

// TestEvidence sends each route what it accepts and what it refuses, and
// compares the answers with evidence.json. RECORD=1 writes the file instead.
//
// Laravel makes keys and tokens from the clock and from random bytes. Inside
// synctest and cryptotest both are the same in every run. No other test can
// stand in this package: Laravel keeps its timers, and Go refuses to use one
// both inside and outside synctest.
func TestEvidence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRecorder(t)
		r.play(t)

		r.compare("routes.json", r.listed())
		r.compare("../../helpdesk.json", r.file())
		r.compare("evidence.json", r.all)

		// Everything once more, for somebody who reads Dutch.
		dutch := newRecorder(t)
		dutch.language = "nl"
		dutch.play(t)
		untranslated(t, r.all, dutch.all)
	})
}

// helpdesk boots the application as production does, without debug details in its errors.
func helpdesk(t *testing.T, r *recorder, env ...map[string]string) *laraveltest.Client {
	options := []laraveltest.Option{
		r.option(env),
		laraveltest.Env(map[string]string{"APP_DEBUG": "false"}),
		laraveltest.FakeDisk("local"),
		laraveltest.FakeDisk("public"),
	}
	for _, vars := range env {
		options = append(options, laraveltest.Env(vars))
	}

	// Go makes UUIDs from the real clock, which synctest moves here in no time.
	// Each run has its own moment, so that one more UUID does not change those of
	// the next run.
	time.Sleep(time.Until(r.begins.Add(time.Duration(r.runs[r.part]) * time.Minute)))
	client := tests.New(ownName{t, fmt.Sprint(r.part, r.runs[r.part])}, options...).TravelTo(opening)
	// Each application begins with the same random bytes, so a new request changes
	// nothing in the others. This comes after the start: Laravel makes a key there
	// with random bytes, but only in a folder whose .env has none.
	cryptotest.SetGlobalRandom(t, 1)
	if r.language != "" {
		client = client.WithHeader("Accept-Language", r.language)
	}

	return client
}

// ownName gives each run invented people of its own. Laravel invents them from
// the name of the test, so without it they would depend on the runs before.
type ownName struct {
	testing.TB
	name string
}

func (t ownName) Name() string { return t.name }

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// dated gives a stored file the time of the test, which it sends as Last-Modified.
func dated(t *testing.T, r *recorder, client *laraveltest.Client, disk, path string) {
	t.Helper()
	r.current.given = append(r.current.given, "file: "+aged(t, client, disk, path))
}

// aged does the same without a word in Given, and returns the path for one.
func aged(t *testing.T, client *laraveltest.Client, disk, path string) string {
	t.Helper()
	file, err := client.Disk(disk).Path(client.Context(), path)
	must(t, err)
	must(t, os.Chtimes(file, opening, opening))

	return path
}

// with copies an object and changes some of its keys.
func with(base, changes object) object {
	merged := object{}
	for key, value := range base {
		merged[key] = value
	}
	for key, value := range changes {
		merged[key] = value
	}

	return merged
}

func asAdmin(user *models.User)      { user.Admin = true }
func asSupervisor(user *models.User) { user.Role = models.RoleSupervisor }
func asBilling(user *models.User)    { user.Role = models.RoleBilling }
func asTechnician(user *models.User) { user.Role = models.RoleTechnician }
func asCustomer(user *models.User)   { user.Role = models.RoleCustomer }

// technician is signed in as somebody who may change the devices.
func technician(t *testing.T, client *laraveltest.Client) *laraveltest.Client {
	t.Helper()
	user := client.Create(factories.User, asTechnician, named("Alex Moss", "alex@example.com"))

	return client.ActingAs(&user)
}

// asBuyer is signed in as a new customer.
func asBuyer(client *laraveltest.Client) *laraveltest.Client {
	user := client.Create(factories.User, asCustomer)

	return client.ActingAs(&user)
}

// personal makes a token with some scopes.
func personal(t *testing.T, client *laraveltest.Client, user *models.User, scopes ...string) string {
	t.Helper()
	token, err := auth.CreateToken(client.Context(), user, "test", auth.WithScopes(scopes...))
	must(t, err)

	return token.PlainText()
}

func named(name, email string) func(*models.User) {
	return func(user *models.User) { user.Name, user.Email = name, email }
}
