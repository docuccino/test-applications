package evidence_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func sam(credit *models.Credit) { credit.Holder = "Sam Hill" }

func frozen(credit *models.Credit) { credit.FrozenBy = new("HD-000012") }

func old(credit *models.Credit) {
	credit.ExpiresOn = date.Date{Year: 2026, Month: time.November, Day: 30}
}

func empty(credit *models.Credit) { credit.Balance = 0 }

func credits(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	billing := client.Create(factories.User, asBilling)
	in := client.ActingAs(&billing)

	store := r.on("POST", "/api/credits")
	store.ok("least", in, 201, "/api/credits", object{"holder": "Sam Hill", "expires_on": "2026-12-02"})
	store.ok("every field", in, 201, "/api/credits", object{"holder": "Sam Hill", "balance": 50_000, "expires_on": "2036-12-31"})
	store.send("nothing right", in, 422, "/api/credits", object{"holder": "", "balance": 50_001, "expires_on": "2026-12-01"})
	store.send("wrong types", in, 422, "/api/credits", object{"holder": 1, "balance": "much", "expires_on": true})
	store.send("empty body", in, 422, "/api/credits", object{})
	store.raw("not JSON", in, 400, "/api/credits", "application/json", "{")

	show := r.on("GET", "/api/credits/{credit}")
	show.ok("found", in, 200, "/api/credits/1", nil)
	show.send("missing", in, 404, "/api/credits/9", nil)
	show.send("not a number", in, 404, "/api/credits/sam", nil)
	show.page("missing, for a browser", in, 404, "/api/credits/9")

	destroy := r.on("DELETE", "/api/credits/{credit}")
	destroy.ok("deleted", in, 204, "/api/credits/1", nil)
	destroy.send("money left", in, 409, "/api/credits/2", nil)
	destroy.send("missing", in, 404, "/api/credits/1", nil)
	agent := client.Create(factories.User)
	show.send("not billing", client.ActingAs(&agent), 403, "/api/credits/2", nil)
}

func creditCharges(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	billing := client.Create(factories.User, asBilling)
	in := client.ActingAs(&billing)
	client.Create(factories.Credit, sam)
	client.Create(factories.Credit, sam, frozen)
	client.Create(factories.Credit, sam, old)

	pay := func(amount int, reference string) object {
		return object{"amount": amount, "reference": reference}
	}
	charge := r.on("POST", "/api/credits/{credit}/charges")
	charge.ok("paid", in, 201, "/api/credits/1/charges", pay(4900, "INV-1"))
	charge.send("used before", in, 409, "/api/credits/1/charges", pay(1, "INV-1"))
	charge.send("too much", in, 402, "/api/credits/1/charges", pay(101, "INV-2"))
	charge.send("frozen", in, 403, "/api/credits/2/charges", pay(1, "INV-3"))
	charge.send("expired", in, 410, "/api/credits/3/charges", pay(1, "INV-4"))
	charge.send("declined", in, 422, "/api/credits/1/charges", pay(1, "TEST-DECLINE"))
	charge.send("declined for now", in, 429, "/api/credits/1/charges", pay(1, "TEST-LIMIT"))
	charge.send("the network is down", in, 502, "/api/credits/1/charges", pay(1, "TEST-DOWN"))
	charge.send("nothing right", in, 422, "/api/credits/1/charges", pay(0, "inv"))
	charge.send("empty body", in, 422, "/api/credits/1/charges", object{})
	charge.send("missing credit", in, 404, "/api/credits/9/charges", pay(1, "INV-5"))
	charge.ok("all that is left", in, 201, "/api/credits/1/charges", pay(100, "INV-6"))
}

func creditStatements(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	billing := client.Create(factories.User, asBilling)
	in := client.ActingAs(&billing)
	client.Create(factories.Credit, sam)

	show := r.on("GET", "/api/credits/{credit}/statements/{month}")
	show.ok("closed month", in, 200, "/api/credits/1/statements/2026-10", nil)
	show.send("not begun", in, 404, "/api/credits/1/statements/2027-01", nil)
	show.send("not over", in, 429, "/api/credits/1/statements/2026-12", nil)
	show.send("being closed", in, 503, "/api/credits/1/statements/2026-11", nil)
	show.page("being closed, for a browser", in, 503, "/api/credits/1/statements/2026-11")
	show.send("not a month", in, 404, "/api/credits/1/statements/latest", nil)
	show.send("missing credit", in, 404, "/api/credits/9/statements/2026-10", nil)

	for i, at := range []time.Time{
		time.Date(2026, time.September, 30, 23, 59, 59, 0, time.UTC),
		time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, time.October, 31, 23, 59, 59, 0, time.UTC),
		time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC),
	} {
		must(t, model.Create(client.Context(), &models.CreditCharge{CreditID: 1, Amount: 250, Reference: fmt.Sprint("ORDER-", i+1), CreatedAt: at, UpdatedAt: at}))
	}
	show.send("charges of the month", in, 200, "/api/credits/1/statements/2026-10", nil)
}

func currencyRates(t *testing.T, r *recorder) {
	client := helpdesk(t, r)

	show := r.on("GET", "/api/rates/{currency}")
	show.ok("known", client, 200, "/api/rates/usd", nil)
	show.send("unknown", client, 422, "/api/rates/gbp", nil)
	show.send("without rates", client, 500, "/api/rates/xts", nil)
}

func terminals(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	in := client.WithHeader("X-Integration-Key", "integration-key")
	client.Create(factories.Credit, sam)
	body := object{"amount": 100, "reference": "COUNTER-1"}

	charge := r.on("POST", "/api/terminals/{credit}/charges")
	charge.ok("open", in, 201, "/api/terminals/1/charges", body)
	charge.send("no key", client, 401, "/api/terminals/1/charges", body)
	client.TravelTo(opening.Add(12 * time.Hour))
	charge.send("closed", in, 503, "/api/terminals/1/charges", body)
}

func legacyTerminals(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	in := client.WithHeader("X-Integration-Key", "integration-key")
	client.Create(factories.Credit, sam)
	client.Create(factories.Credit, sam, old)

	balance := r.on("GET", "/api/legacy/credits/{credit}/balance")
	balance.ok("found", in, 200, "/api/legacy/credits/1/balance", nil)
	balance.send("missing", in, 200, "/api/legacy/credits/9/balance", nil)
	balance.send("expired", in, 200, "/api/legacy/credits/2/balance", nil)
	balance.send("no key", client, 401, "/api/legacy/credits/1/balance", nil)
}
