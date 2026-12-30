// Package evidence_test records what every route really answers.
package evidence_test

import (
	"os"
	"testing"
	"testing/cryptotest"
	"testing/synctest"
	"time"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type object = map[string]any

// opening is the moment every test starts at.
var opening = time.Date(2026, time.December, 1, 9, 30, 0, 0, time.UTC)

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
		for _, part := range []struct {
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
		} {
			t.Log(part.name)
			part.record(t, r)
		}

		r.covered()
		r.compare("routes.json", r.listing)
		r.compare("evidence.json", r.all)
	})
}

// helpdesk boots the application as production does, without debug details in its errors.
func helpdesk(t *testing.T, env ...map[string]string) *laraveltest.Client {
	options := []laraveltest.Option{
		laraveltest.Env(map[string]string{"APP_DEBUG": "false"}),
		laraveltest.FakeDisk("local"),
		laraveltest.FakeDisk("public"),
	}
	for _, vars := range env {
		options = append(options, laraveltest.Env(vars))
	}

	client := tests.New(t, options...).TravelTo(opening)
	// Each application begins with the same random bytes, so a new request changes
	// nothing in the others. This comes after the start: Laravel makes a key there
	// with random bytes, but only in a folder whose .env has none.
	cryptotest.SetGlobalRandom(t, 1)

	return client
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// dated gives a stored file the time of the test, which it sends as Last-Modified.
func dated(t *testing.T, client *laraveltest.Client, disk, path string) {
	t.Helper()
	file, err := client.Disk(disk).Path(client.Context(), path)
	must(t, err)
	must(t, os.Chtimes(file, opening, opening))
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

func named(name, email string) func(*models.User) {
	return func(user *models.User) { user.Name, user.Email = name, email }
}
