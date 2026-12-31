package evidence_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/aitest"
	"go.laravel.com/auth/social"
	"go.laravel.com/feature"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/agents"
	"app/billing"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/signature"
)

func inboundPayments(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	client.Create(factories.Invoice, func(invoice *models.Invoice) {
		invoice.Number, invoice.Status = "2026-0007", models.InvoiceSent
	})
	stopped := client.Create(factories.Invoice, func(invoice *models.Invoice) {
		invoice.Number, invoice.Status = "2026-0008", models.InvoicePaying
	})
	attempt := billing.Payment{InvoiceID: stopped.ID, Key: "attempt-1", ChargingUntil: opening.Add(time.Minute)}
	must(t, model.Create(client.Context(), &attempt))
	const target = "/api/inbound/payments"
	signed := func(at time.Time, body string) *laraveltest.Client {
		return client.WithHeader("X-Payment-Signature", signature.Sign("payments-secret", at, []byte(body)))
	}
	paid := `{"id":"evt_1","type":"payment.succeeded","invoice":"2026-0007"}`

	store := r.on("POST", target)
	store.raw("paid", signed(opening, paid), 202, target, "application/json", paid)
	store.raw("the same event again", signed(opening, paid), 202, target, "application/json", paid)
	failed := `{"id":"evt_2","type":"payment.failed","invoice":"2026-0008","key":"` + attempt.GatewayKey() + `"}`
	store.raw("failed", signed(opening, failed), 202, target, "application/json", failed)
	late := `{"id":"evt_4","type":"payment.failed","invoice":"2026-0007","key":"` + attempt.GatewayKey() + `"}`
	store.raw("a failure of no attempt that we know", signed(opening, late), 202, target, "application/json", late)
	keyless := `{"id":"evt_5","type":"payment.failed","invoice":"2026-0008"}`
	store.raw("a failure without its key", signed(opening, keyless), 422, target, "application/json", keyless)
	store.raw("no signature", client, 401, target, "application/json", paid)
	store.raw("signature of another body", signed(opening, failed), 401, target, "application/json", paid)
	store.raw("sent long ago", signed(opening.Add(-time.Hour), paid), 401, target, "application/json", paid)
	unknown := `{"id":"evt_3","type":"payment.succeeded","invoice":"2026-9999"}`
	store.raw("no such invoice", signed(opening, unknown), 404, target, "application/json", unknown)
	wrong := `{"id":"","type":"payment.lost"}`
	store.raw("nothing right", signed(opening, wrong), 422, target, "application/json", wrong)
}

func beta(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	show := r.on("GET", "/api/framework/beta")
	show.send("not switched on", client, 400, "/api/framework/beta", nil)
	feature.Fake(client.Context(), features.PassLayout, "wide")
	show.given("the passes are made in the wide layout").ok("switched on", client, 200, "/api/framework/beta", nil)
}

func repairs(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	in := technician(t, client)
	fake := aitest.New(client).PreventStrayPrompts()

	store := r.on("POST", "/api/framework/repairs")
	problem := object{"problem": "The router does not start."}
	fake.Respond(aitest.Text("Press reset for ten seconds."))
	store.ok("no part needed", in, 200, "/api/framework/repairs", problem)
	fake.Respond(aitest.Reply{}.CallWithID("call_1", "order_part", agents.PartOrder{Serial: "RT-1000", Part: "power supply"}))
	token := textAt(store.send("waits for approval", in, 200, "/api/framework/repairs", problem), "approval_token")
	store.send("no problem", in, 422, "/api/framework/repairs", object{})
	fake.Respond(aitest.RateLimited())
	store.send("the provider is busy", in, 503, "/api/framework/repairs", problem)

	again := func() string {
		fake.Respond(aitest.Reply{}.CallWithID("call_1", "order_part", agents.PartOrder{Serial: "RT-1000", Part: "power supply"}))
		var asked struct {
			Token string `json:"approval_token"`
		}
		must(t, json.Unmarshal([]byte(in.PostJSON("/api/framework/repairs", problem).Body), &asked))

		return asked.Token
	}

	decide := r.on("POST", "/api/framework/repairs/decisions")
	fake.Respond(aitest.Text("The power supply is ordered."))
	decide.ok("approved", in, 200, "/api/framework/repairs/decisions", object{"approval_token": token, "decisions": object{"call_1": true}})
	decide.send("approved before", in, 409, "/api/framework/repairs/decisions", object{"approval_token": token, "decisions": object{"call_1": true}})
	token = again()
	fake.Respond(aitest.Text("Then check the cable first."))
	decide.send("denied", in, 200, "/api/framework/repairs/decisions", object{"approval_token": token, "decisions": object{"call_1": false}})
	decide.send("another call", in, 409, "/api/framework/repairs/decisions", object{"approval_token": again(), "decisions": object{"call_9": true}})
	decide.send("changed token", in, 409, "/api/framework/repairs/decisions", object{"approval_token": "nothing", "decisions": object{"call_1": true}})
	decide.send("empty body", in, 422, "/api/framework/repairs/decisions", object{})
}

func pickups(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	_, devices := stock(t, client)
	in := technician(t, client)

	target := "/api/framework/devices/" + devices[0].ID.String() + "/pickups"
	store := r.on("POST", "/api/framework/devices/{device}/pickups")
	links := store.ok("started", in, 202, target, nil)
	store.send("missing device", in, 404, "/api/framework/devices/019b0000-0000-7000-8000-000000000000/pickups", nil)

	path := func(link string) string {
		at, err := url.Parse(link)
		must(t, err)

		return at.RequestURI()
	}
	confirm := path(textAt(links, "confirm_url"))
	resume := r.on("GET", "/_workflow/resume")
	resume.ok("the customer confirms", client, 202, confirm, nil)
	resume.send("a second time", client, 202, confirm, nil)
	resume.send("changed link", client, 403, confirm+"0", nil)
	courier := path(textAt(links, "courier_url"))
	webhook := r.on("POST", "/_workflow/resume")
	webhook.raw("not JSON", client, 400, courier, "application/json", "{")
	webhook.ok("the courier has it", client, 202, courier, object{"barcode": "PX-1", "grams": 1200, "note": nil})
}

func slackInteractions(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	ticket := client.Create(factories.Ticket, func(ticket *models.Ticket) { ticket.Status = models.TicketOpen })
	client.Create(factories.User, func(user *models.User) { user.SlackID = new("U1") })
	const target = "/api/framework/slack/interactions"
	press := func(user string) string {
		value, _ := json.Marshal(object{"ticket_id": ticket.ID})
		payload, _ := json.Marshal(object{
			"type": "block_actions", "user": object{"id": user, "team_id": "T1"}, "team": object{"id": "T1"},
			"container":    object{"channel_id": "C1", "message_ts": "1796117400.000100"},
			"response_url": "https://slack.example.com/actions/1",
			"actions":      []object{{"type": "button", "action_id": "take-ticket#1", "value": string(value)}},
		})

		return url.Values{"payload": {string(payload)}}.Encode()
	}
	signed := func(at time.Time, body string) *laraveltest.Client {
		mac := hmac.New(sha256.New, []byte("slack-secret"))
		fmt.Fprintf(mac, "v0:%d:%s", at.Unix(), body)

		return client.WithHeader("X-Slack-Request-Timestamp", fmt.Sprint(at.Unix())).
			WithHeader("X-Slack-Signature", "v0="+hex.EncodeToString(mac.Sum(nil)))
	}
	const form = "application/x-www-form-urlencoded"

	store := r.on("POST", target)
	after := func(want models.TicketStatus) {
		moved, err := model.Find[models.Ticket](client.Context(), ticket.ID)
		must(t, err)
		if moved.Status != want {
			t.Errorf("the ticket is %s after the button, not %s", moved.Status, want)
		}
	}
	stranger, take := press("U9"), press("U1")
	store.raw("somebody we do not know", signed(opening, stranger), 200, target, form, stranger)
	after(models.TicketOpen)
	store.raw("the button is pressed", signed(opening, take), 200, target, form, take)
	after(models.TicketPending)
	store.raw("no signature", client, 401, target, form, take)
	store.raw("sent long ago", signed(opening.Add(-time.Hour), take), 401, target, form, take)
	store.raw("no payload", signed(opening, "a=b"), 400, target, form, "a=b")
	store.raw("we have no secret", helpdesk(t, r, map[string]string{"SLACK_SIGNING_SECRET": ""}), 401, target, form, take)
}

func socialSignIn(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	client.Create(factories.User, asCustomer, named("Kim Vale", "kim@example.com"))

	begin := r.on("GET", "/auth/{provider}/redirect")
	begin.ok("to the provider", client.NewBrowser().FakeSocial(social.Google, &social.Profile{ID: "g-1"}), 302, "/auth/google/redirect", nil)
	begin.send("a provider we do not have", client.NewBrowser(), 404, "/auth/nothing/redirect", nil)

	back := r.on("GET", "/auth/{provider}/callback")
	as := func(profile social.Profile) *laraveltest.Client {
		return client.NewBrowser().FakeSocial(social.Google, &profile)
	}
	lee := social.Profile{Provider: social.Google, ID: "g-2", Name: "Lee Marsh", Email: "lee@example.com", EmailVerified: true}
	back.ok("new customer", as(lee), 200, "/auth/google/callback", nil)
	back.send("known customer", as(lee), 200, "/auth/google/callback", nil)
	back.send("address has an account", as(social.Profile{Provider: social.Google, ID: "g-3", Email: "kim@example.com", EmailVerified: true}), 409, "/auth/google/callback", nil)
	back.send("address not confirmed", as(social.Profile{Provider: social.Google, ID: "g-4", Email: "new@example.com"}), 403, "/auth/google/callback", nil)
	back.send("the customer said no", client.NewBrowser().FakeSocialDenied(social.Google), 403, "/auth/google/callback", nil)
	back.send("a provider we do not have", client.NewBrowser(), 404, "/auth/nothing/callback", nil)
}

func broadcasting(t *testing.T, r *recorder) {
	client := helpdesk(t, r, map[string]string{
		"BROADCAST_CONNECTION": "reverb", "REVERB_APP_ID": "helpdesk", "REVERB_APP_KEY": "live-key", "REVERB_APP_SECRET": "live-secret",
		"REVERB_HOST": "live.example.com", "REVERB_PORT": "443", "REVERB_SCHEME": "https",
	})
	agent := client.Create(factories.User, named("Alex Moss", "alex@example.com"))
	customer := client.Create(factories.User, asCustomer)
	client.Create(factories.Ticket)
	team := client.Create(factories.Team)
	must(t, model.AttachTo(client.Context(), &team, "members", agent.ID))
	in := client.ActingAs(&agent)

	const target = "/broadcasting/auth"
	join := func(channel string) object { return object{"socket_id": "1234.5678", "channel_name": channel} }
	store := r.on("POST", target)
	store.ok("private", in, 200, target, join("private-tickets.1"))
	store.send("presence", in, 200, target, join("presence-teams.1"))
	store.send("guest", client.NewBrowser(), 403, target, join("private-tickets.1"))
	store.send("customer", client.ActingAs(&customer), 403, target, join("private-tickets.1"))
	store.send("no such ticket", in, 403, target, join("private-tickets.9"))
	store.send("unknown channel", in, 403, target, join("private-nothing"))
	store.send("bad socket", in, 400, target, object{"socket_id": "1", "channel_name": "private-tickets.1"})
}
