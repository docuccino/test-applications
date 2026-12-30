package feature_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	laravel "go.laravel.com"
	"go.laravel.com/mail"
	"net/http"
	"net/url"
	"sync"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/billing"
	"app/database/factories"
	"app/models"
	"app/signature"
	"app/tests"
)

// Each test here has others behave as they really do: they answer late or not
// at all, and they send things twice. A fake that is kinder hides mistakes.

func pay(in *laraveltest.Client, invoice models.Invoice, key, card string) *webtest.Response {
	return in.WithHeader("Idempotency-Key", key).PostJSON("/api/invoices/"+invoice.ID.String()+"/payments", object{"token": card})
}

// tell sends an event as the payment provider does.
func tell(t *testing.T, client *laraveltest.Client, event object) *webtest.Response {
	t.Helper()
	body, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}

	return client.WithHeader("X-Payment-Signature", signature.Sign("payments-secret", date.Now(client.Context()), body)).
		PostJSON("/api/inbound/payments", json.RawMessage(body))
}

func statusOf(t *testing.T, client *laraveltest.Client, invoice models.Invoice) models.InvoiceStatus {
	t.Helper()
	now, err := model.Find[models.Invoice](client.Context(), invoice.ID)
	if err != nil {
		t.Fatal(err)
	}

	return now.Status
}

func TestOneKeyForTwoInvoicesIsTwoPayments(t *testing.T) {
	client := tests.New(t)
	clerk, other := client.Create(factories.User, with(models.RoleBilling, false)), client.Create(factories.User, with(models.RoleBilling, false))
	customer := client.Create(factories.Customer)
	var receipts [2]struct{ Transaction string }
	for i, who := range []models.User{clerk, other} {
		res := pay(client.ActingAs(&who), client.Create(factories.Invoice.For(customer)), "attempt-1", "tok_visa")
		expect(t, res, 201, "the payment")
		decode(t, res, &receipts[i])
	}
	if receipts[0].Transaction == receipts[1].Transaction {
		t.Errorf("both invoices are paid with the one charge %s", receipts[0].Transaction)
	}
}

func TestAPaymentWithoutAnAnswerIsAskedForAgain(t *testing.T) {
	client := tests.New(t)
	clerk := client.Create(factories.User, with(models.RoleBilling, false))
	invoice := client.Create(factories.Invoice.For(client.Create(factories.Customer)))
	in := client.ActingAs(&clerk)

	expect(t, pay(in, invoice, "a", "tok_timeout"), 503, "no answer")
	// The money may be gone, so nobody may take it a second time.
	expect(t, pay(in, invoice, "b", "tok_visa"), 409, "another payment")
	expect(t, in.DeleteJSON("/api/invoices/"+invoice.ID.String(), nil), 409, "voiding")
	expect(t, pay(in, invoice, "a", "tok_timeout"), 201, "the same payment")
	if got := statusOf(t, client, invoice); got != models.InvoicePaid {
		t.Errorf("the invoice is %s", got)
	}
}

func TestEveryWayOutOfPaying(t *testing.T) {
	client := tests.New(t)
	clerk := client.Create(factories.User, with(models.RoleBilling, false))
	customer := client.Create(factories.Customer)
	in := client.ActingAs(&clerk)
	// stopped is an invoice that we left while its card was charged.
	stopped := func() models.Invoice {
		invoice := client.Create(factories.Invoice.For(customer), func(i *models.Invoice) { i.Status = models.InvoicePaying })
		if err := model.Create(client.Context(), &billing.Payment{InvoiceID: invoice.ID, Key: "a", ChargingUntil: date.Now(client.Context()).Add(time.Minute)}); err != nil {
			t.Fatal(err)
		}

		return invoice
	}

	failed := stopped()
	expect(t, pay(in, failed, "a", "tok_visa"), 409, "paying again before the provider said anything")
	expect(t, tell(t, client, object{"id": "e1", "type": "payment.failed", "invoice": failed.Number, "key": failed.ID.String() + ":z"}), 202, "another attempt failed")
	if got := statusOf(t, client, failed); got != models.InvoicePaying {
		t.Errorf("the failure of another attempt made the invoice %s", got)
	}
	expect(t, tell(t, client, object{"id": "e2", "type": "payment.failed", "invoice": failed.Number, "key": failed.ID.String() + ":a"}), 202, "the attempt failed")
	if got := statusOf(t, client, failed); got != models.InvoiceSent {
		t.Errorf("the invoice is %s after its payment failed", got)
	}
	expect(t, pay(in, failed, "a", "tok_visa"), 201, "paying after the failure")
	expect(t, tell(t, client, object{"id": "e3", "type": "payment.failed", "invoice": failed.Number, "key": failed.ID.String() + ":a"}), 202, "a late failure")
	if got := statusOf(t, client, failed); got != models.InvoicePaid {
		t.Errorf("a late failure made a paid invoice %s", got)
	}

	paid := stopped()
	expect(t, tell(t, client, object{"id": "e4", "type": "payment.succeeded", "invoice": paid.Number}), 202, "the attempt succeeded")
	if got := statusOf(t, client, paid); got != models.InvoicePaid {
		t.Errorf("the invoice is %s after its payment succeeded", got)
	}

	void := stopped()
	expect(t, tell(t, client, object{"id": "e5", "type": "payment.failed", "invoice": void.Number, "key": void.ID.String() + ":a"}), 202, "the attempt failed")
	expect(t, in.DeleteJSON("/api/invoices/"+void.ID.String(), nil), 200, "voiding after the failure")
}

func TestAStoppedPaymentGoesOnWithItsOwnKey(t *testing.T) {
	client := tests.New(t)
	clerk := client.Create(factories.User, with(models.RoleBilling, false))
	invoice := client.Create(factories.Invoice.For(client.Create(factories.Customer)), func(i *models.Invoice) { i.Status = models.InvoicePaying })
	if err := model.Create(client.Context(), &billing.Payment{InvoiceID: invoice.ID, Key: "a", ChargingUntil: date.Now(client.Context()).Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	client.Travel(2 * time.Minute)
	in := client.ActingAs(&clerk)
	expect(t, pay(in, invoice, "b", "tok_visa"), 409, "another key")
	expect(t, pay(in, invoice, "a", "tok_visa"), 201, "the same key")
}

func TestAMailThatComesTwiceIsOneTicket(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.Customer)
	in := client.WithHeader("X-Integration-Key", "integration-key")
	message := object{
		"message_id": "018f3c5e-8f5a-7c3e-9b1a-0242ac120002", "from": customer.Email, "subject": "Help", "text": "It broke.",
		"received_at": "2026-12-01T09:00:00Z", "sender_ip": "192.0.2.1",
	}
	first, second := in.PostJSON("/api/inbound/emails", message), in.PostJSON("/api/inbound/emails", message)
	expect(t, first, 202, "the mail")
	expect(t, second, 202, "the same mail")
	if first.Body != second.Body {
		t.Errorf("one mail became two tickets: %s and %s", first.Body, second.Body)
	}
}

func TestARefusedWebhookIsNotDelivered(t *testing.T) {
	client := tests.New(t)
	agent := client.Create(factories.User)
	in := client.ActingAs(&agent)
	httpclienttest.New(client).Respond("hooks.example.com/*", httpclienttest.Status(500))
	expect(t, in.PostJSON("/api/webhooks", object{"url": "https://hooks.example.com/a", "secret": "0123456789abcdef", "events": []string{"ticket.created"}}), 201, "the webhook")
	expect(t, in.PostJSON("/api/webhooks/1/deliveries", nil), 200, "the delivery")
	hook, err := model.Find[models.Webhook](client.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if hook.LastDeliveredAt != nil {
		t.Error("the other application answered 500, but the webhook has the time of a delivery")
	}
}

type noMail struct{}

func (noMail) Send(context.Context, *mail.Email) error { return errors.New("the mail server is down") }

func TestAMailServerThatIsDown(t *testing.T) {
	client := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Mailers = map[string]mail.Transport{"log": noMail{}}
	}))
	user := client.Create(factories.User)
	known := client.PostJSON("/passwords/links", object{"email": user.Email})
	unknown := client.PostJSON("/passwords/links", object{"email": "nobody@example.com"})
	if known.Status != unknown.Status || known.Body != unknown.Body {
		t.Errorf("the answers tell which address has an account: %d %s and %d %s", known.Status, known.Body, unknown.Status, unknown.Body)
	}
	join := object{
		"name": "Robin Vale", "email": "robin@example.com", "password": "Correct-horse-9", "handle": "robin",
		"born_on": "1990-01-01", "plan": "personal",
	}
	expect(t, client.PostJSON("/api/v2/registrations", join), 201, "signing up")
}

func TestPlacesAreSoldOnce(t *testing.T) {
	client := parallel(t)
	course := client.Create(factories.Course)
	slot := client.Create(factories.Slot, func(s *models.Slot) {
		s.CourseID, s.Capacity, s.StartsAt = course.ID, 2, time.Now().Add(48*time.Hour)
	})
	var all sync.WaitGroup
	for i := range 12 {
		all.Go(func() {
			email := fmt.Sprintf("buyer%d@example.com", i)
			res := client.NewBrowser().WithIP(fmt.Sprintf("192.0.2.%d", i+1)).PostJSON("/api/v2/bookings", object{"slot_id": slot.ID, "name": "Robin", "email": email, "email_again": email, "seats": 1})
			if res.Status != 201 && res.Status != 409 {
				t.Errorf("%d: %s (%v)", res.Status, res.Body, res.Cause)
			}
		})
	}
	all.Wait()
	if sold, err := model.Query[models.Booking]().Count(client.Context()); err != nil || sold != 2 {
		t.Errorf("%d of 2 places are sold (%v)", sold, err)
	}
}

func TestACustomerCannotPressAButtonInSlack(t *testing.T) {
	client := tests.New(t)
	for _, role := range []models.Role{models.RoleCustomer, models.RoleAgent} {
		ticket := client.Create(factories.Ticket.For(client.Create(factories.Customer)), func(ticket *models.Ticket) { ticket.Status = models.TicketOpen })
		client.Create(factories.User, with(role, false), func(user *models.User) { user.SlackID = new("U-" + string(role)) })
		payload, err := json.Marshal(object{
			"type": "block_actions", "user": object{"id": "U-" + role, "team_id": "T1"}, "team": object{"id": "T1"},
			"container": object{"channel_id": "C1", "message_ts": "1.1"}, "response_url": "https://slack.example.com/actions/1",
			"actions": []object{{"type": "button", "action_id": "take-ticket#1", "value": fmt.Sprintf(`{"ticket_id":%d}`, ticket.ID)}},
		})
		if err != nil {
			t.Fatal(err)
		}
		form := url.Values{"payload": {string(payload)}}
		at := date.Now(client.Context()).Unix()
		mac := hmac.New(sha256.New, []byte("slack-secret"))
		fmt.Fprintf(mac, "v0:%d:%s", at, form.Encode())
		res := client.WithHeader("X-Slack-Request-Timestamp", fmt.Sprint(at)).
			WithHeader("X-Slack-Signature", "v0="+hex.EncodeToString(mac.Sum(nil))).
			Post("/api/framework/slack/interactions", form)
		expect(t, res, http.StatusOK, "the button")
		now, err := model.Find[models.Ticket](client.Context(), ticket.ID)
		if err != nil {
			t.Fatal(err)
		}
		if moved := now.Status != models.TicketOpen; moved != (role == models.RoleAgent) {
			t.Errorf("the ticket is %s after the button of the role %s", now.Status, role)
		}
	}
}

func TestNobodyUsesUpTheBookingsOfAnother(t *testing.T) {
	client := tests.New(t)
	order := object{"slot_id": 1, "name": "Robin", "email": "kim@example.com", "email_again": "kim@example.com", "seats": 1}
	for range 6 {
		client.NewBrowser().WithIP("192.0.2.66").PostJSON("/api/v2/bookings", order)
	}
	expect(t, client.NewBrowser().WithIP("192.0.2.66").PostJSON("/api/v2/bookings", order), 429, "too often")
	expect(t, client.NewBrowser().WithIP("192.0.2.1").PostJSON("/api/v2/bookings", order), 404, "the owner of the address")
}

func TestATokenCannotConfirmAPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, with(models.RoleCustomer, false))
	expect(t, tokenOf(t, client, user, "account").GetJSON("/api/v2/card"), http.StatusLocked, "the card with a token")
}
