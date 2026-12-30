package feature_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/accounts"
	"app/bootstrap"
	"app/database/factories"
	"app/models"
	"app/tests"
	"app/ticketing"
	"app/training"
)

// Two requests at once for one account: the first writes while the second, which
// looked at the account before, is on its way.

const newPassword = "Another-password-1"

// late is a body that arrives after something else happened. The account is
// loaded by then, because that comes before the body is read.
type late struct {
	first func()
	once  sync.Once
	io.Reader
}

func (l *late) Read(into []byte) (int, error) {
	l.once.Do(l.first)

	return l.Reader.Read(into)
}

func changePassword(t *testing.T, client *laraveltest.Client, user models.User) {
	t.Helper()
	expect(t, tokenOf(t, client, user, "account").PutJSON("/api/profile/password", object{
		"current_password": password, "password": newPassword, "password_confirmation": newPassword,
	}), 204, "the owner changes the password")
}

func TestOneOfTwoChangesOfAnAccountWins(t *testing.T) {
	const password2 = `{"current_password":"password","password":"The-second-one-1","password_confirmation":"The-second-one-1"}`
	twoFactor := func(t *testing.T, client *laraveltest.Client, user models.User) {
		credentials, err := auth.GenerateTwoFactorCredentials(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if err := model.Update(client.Context(), &user, db.Values{"two_factor": crypt.NewEncrypted(credentials)}); err != nil {
			t.Fatal(err)
		}
	}
	for name, test := range map[string]struct {
		first              func(*testing.T, *laraveltest.Client, models.User)
		method, path, body string
		signsIn            string
	}{
		"the password twice":                 {changePassword, "PUT", "/api/profile/password", password2, newPassword},
		"the address after the password":     {changePassword, "PATCH", "/api/profile", `{"current_password":"password","email":"second@example.com"}`, newPassword},
		"the password after a second factor": {twoFactor, "PUT", "/api/profile/password", password2, password},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)
			body := &late{first: func() { test.first(t, client, user) }, Reader: strings.NewReader(test.body)}
			request, err := http.NewRequest(test.method, test.path, body)
			if err != nil {
				t.Fatal(err)
			}
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("Accept", "application/json")
			expect(t, tokenOf(t, client, user, "account").Do(request), 409, "the second request")
			expect(t, client.NewBrowser().PostJSON("/auth/session", object{"email": user.Email, "password": test.signsIn}), 200, "signing in as the first left it")
		})
	}
}

func TestANewPasswordAlsoEndsATokenThatIsBeingMade(t *testing.T) {
	for path, body := range map[string]object{
		"/api/tokens":    {"device": "Phone"},
		"/api/v2/tokens": {"device_name": "Phone"},
	} {
		var once sync.Once
		var client *laraveltest.Client
		var user models.User
		options := bootstrap.Options()
		options.Listeners = append(options.Listeners, laravel.ListenAtDispatch(func(context.Context, auth.CredentialsValidated[models.User]) error {
			once.Do(func() { changePassword(t, client, user) })

			return nil
		}))
		client = laraveltest.New(t, options, laraveltest.Env(tests.Env), laraveltest.RefreshDatabase)
		user = client.Create(factories.User)

		body["email"], body["password"] = user.Email, password
		expect(t, client.PostJSON(path, body), 409, path)
		client.AssertDatabaseEmpty("personal_access_tokens")
	}
}

// A link in a mail proves the address that it was sent to, and no other.
func TestALinkVerifiesOnlyTheAddressItWasSentTo(t *testing.T) {
	client := tests.New(t)
	loaded := client.Create(factories.User, func(user *models.User) { user.EmailVerifiedAt = nil })
	other := loaded
	if err := model.Update(client.Context(), &other, db.Values{"email": "other@example.com"}); err != nil {
		t.Fatal(err)
	}
	if err := (accounts.Users{}).MarkEmailAsVerified(client.Context(), &loaded); err == nil {
		t.Error("a link for the old address verified the new one")
	}
	client.AssertDatabaseHas("users", db.Values{"id": loaded.ID, "email_verified_at": nil})
}

func TestTheLastWebhookIsStoredOnce(t *testing.T) {
	client := parallel(t)
	agent := client.Create(factories.User)
	in := client.ActingAs(&agent)
	var all sync.WaitGroup
	for range 60 {
		all.Go(func() {
			res := in.PostJSON("/api/webhooks", object{"url": "https://hooks.example.com/a", "secret": "0123456789abcdef", "events": []string{"ticket.created"}})
			if res.Status != 201 && res.Status != 422 {
				t.Errorf("%d: %s (%v)", res.Status, res.Body, res.Cause)
			}
		})
	}
	all.Wait()
	client.AssertDatabaseCount("webhooks", 3)
}

// The customer is deleted while a ticket is on its way, after its form was checked.
func TestADeletedCustomerGetsNoTicket(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.Customer)
	if err := model.Update(client.Context(), &customer, db.Values{"deleted_at": time.Now()}); err != nil {
		t.Fatal(err)
	}
	ticket := models.Ticket{CustomerID: customer.ID, Subject: "It broke", Body: "Again.", Status: models.TicketOpen, Priority: models.PriorityLow, Channel: models.ChannelWeb}
	if err := ticketing.Open(client.Context(), &ticket, nil); err == nil {
		t.Error("a deleted customer got a ticket")
	}
}

func TestADeviceIsLentOnce(t *testing.T) {
	client := parallel(t)
	technician, device := client.Create(factories.User, with(models.RoleTechnician, false)), client.Create(factories.Device, func(d *models.Device) { d.InService = false })
	in, today := client.ActingAs(&technician), time.Now()
	loan := func(from, until int) object {
		return object{
			"device_id": device.ID.String(), "borrower": "Garden Centre", "contact": "garden@example.com", "courier_code": "VAN12", "box_number": "120045",
			"starts_on": today.AddDate(0, 0, from).Format(time.DateOnly), "due_on": today.AddDate(0, 0, until).Format(time.DateOnly),
			"insurance": 240000, "terms": true, "resale": false, "handling": []string{"padded"},
		}
	}
	var all sync.WaitGroup
	for range 60 {
		all.Go(func() {
			res := in.PostJSON("/api/v2/loans", loan(1, 10))
			// The client follows the redirect to the loan.
			if res.Status != 200 && res.Status != 409 {
				t.Errorf("%d: %s (%v)", res.Status, res.Body, res.Cause)
			}
		})
	}
	all.Wait()
	client.AssertDatabaseCount("loans", 1)
	expect(t, in.PostJSON("/api/v2/loans", loan(10, 20)), 409, "a loan that starts on the day the first one ends")
	expect(t, in.PostJSON("/api/v2/loans", loan(11, 20)), 200, "a loan after the first one")
}

func TestASlotIsHeldForOneCustomer(t *testing.T) {
	client := tests.New(t)
	var all sync.WaitGroup
	var holding atomic.Int64
	for user := range int64(60) {
		all.Go(func() {
			_, err := training.Hold(client.Context(), 1, user, time.Minute)
			var held *training.HeldError
			if err == nil {
				holding.Add(1)
			} else if !errors.As(err, &held) {
				t.Error(err)
			}
		})
	}
	all.Wait()
	if holding.Load() != 1 {
		t.Errorf("%d customers hold one slot", holding.Load())
	}
}

func TestATicketMovesOnce(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.Ticket, func(ticket *models.Ticket) { ticket.Status = models.TicketOpen })
	second := first
	if err := ticketing.Move(client.Context(), &first, models.TicketResolved, "Done."); err != nil {
		t.Fatal(err)
	}
	var refused *ticketing.TransitionError
	if err := ticketing.Move(client.Context(), &second, models.TicketPending, ""); !errors.As(err, &refused) {
		t.Errorf("a ticket that was resolved meanwhile: %v", err)
	}
	client.AssertDatabaseHas("tickets", db.Values{"id": first.ID, "status": models.TicketResolved})
}

func TestOneOfTwoWithTheSameNameIsStored(t *testing.T) {
	address := object{"line1": "2 High Street", "city": "Riverton", "postal_code": "9876 ZX", "country": "NL"}
	for table, body := range map[string]object{
		"teams":      {"name": "Returns", "settings": object{}},
		"tags":       {"name": "urgent", "color": "#ff8800"},
		"categories": {"name": "Orders"},
		"customers":  {"name": "Kim Vale", "email": "kim@example.com", "plan": "free", "address": address},
	} {
		t.Run(table, func(t *testing.T) {
			client := parallel(t)
			boss := client.Create(factories.User, with(models.RoleSupervisor, true))
			in := client.ActingAs(&boss)
			var all sync.WaitGroup
			for range 60 {
				all.Go(func() {
					res := in.PostJSON("/api/"+table, body)
					if res.Status != 201 && res.Status != 422 {
						t.Errorf("%d: %s (%v)", res.Status, res.Body, res.Cause)
					}
				})
			}
			all.Wait()
			client.AssertDatabaseCount(table, 1)
		})
	}
}

func TestATagIsAddedOnce(t *testing.T) {
	client := parallel(t)
	agent, tag := client.Create(factories.User), client.Create(factories.Tag)
	client.Create(factories.Ticket)
	in := client.ActingAs(&agent)
	var all sync.WaitGroup
	for range 60 {
		all.Go(func() {
			res := in.PutJSON("/api/tickets/1/tags", object{"tag_ids": []int64{tag.ID}})
			if res.Status != 200 {
				t.Errorf("%d: %s (%v)", res.Status, res.Body, res.Cause)
			}
		})
	}
	all.Wait()
	client.AssertDatabaseCount("taggables", 1)
}

func TestCoversAtOnceLeaveOneFile(t *testing.T) {
	client := parallel(t, laraveltest.FakeDisk("local"))
	author, category := client.Create(factories.User), client.Create(factories.Category)
	in := client.ActingAs(&author)
	for i := range 20 {
		slug := fmt.Sprint("article-", i)
		client.Create(factories.Article.For(category), func(article *models.Article) { article.UserID, article.Slug = author.ID, slug })
		var all sync.WaitGroup
		for range 3 {
			all.Go(func() {
				res := in.Upload("/api/articles/"+slug+"/cover", url.Values{"alt": {"An order"}}, webtest.FakeImage("image", "a.png", 8, 8))
				if res.Status != 201 && res.Status != 404 {
					t.Errorf("a cover: %d: %s (%v)", res.Status, res.Body, res.Cause)
				}
			})
		}
		if i%2 == 0 {
			all.Go(func() { expect(t, in.DeleteJSON("/api/articles/"+slug, nil), 204, "deleting the article") })
		}
		all.Wait()
	}
	client.AssertDatabaseCount("attachments", 10)
	stored(t, client, "local", "covers", 10, "the ten articles that are left")
}
