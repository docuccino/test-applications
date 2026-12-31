package feature_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/aitest"
	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/agents"
	"app/billing"
	"app/bootstrap"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

// Each test here sends an attack that worked once. SECURITY.md names the
// classes that they belong to.

type object = map[string]any

const password = "password"

func with(role models.Role, admin bool) func(*models.User) {
	return func(user *models.User) { user.Role, user.Admin = role, admin }
}

// tokenOf signs in with a real token, which has only the scopes given.
func tokenOf(t *testing.T, client *laraveltest.Client, user models.User, scopes ...string) *laraveltest.Client {
	t.Helper()
	token, err := auth.CreateToken(client.Context(), &user, "test", auth.WithScopes(scopes...))
	if err != nil {
		t.Fatal(err)
	}

	return client.WithToken(token.PlainText())
}

func decode(t *testing.T, res *webtest.Response, into any) {
	t.Helper()
	if err := json.Unmarshal([]byte(res.Body), into); err != nil {
		t.Fatalf("%v: %.200s", err, res.Body)
	}
}

func expect(t *testing.T, res *webtest.Response, status int, what string) {
	t.Helper()
	if res.Status != status {
		t.Errorf("%s: %d, want %d: %.200s", what, res.Status, status, res.Body)
	}
}

func hides(t *testing.T, res *webtest.Response, secrets ...string) {
	t.Helper()
	for _, secret := range secrets {
		if strings.Contains(res.Body, secret) {
			t.Errorf("the answer shows %q: %.300s", secret, res.Body)
		}
	}
}

func TestATokenForSomethingElseCannotTakeOverTheAccount(t *testing.T) {
	client := tests.New(t)
	boss := client.Create(factories.User, with(models.RoleSupervisor, true))

	narrow := tokenOf(t, client, boss, "devices:read")
	expect(t, narrow.PatchJSON("/api/profile", object{"email": "attacker@example.com"}), 403, "changing the address")
	expect(t, narrow.GetJSON("/api/tokens"), 403, "listing the tokens")
	expect(t, narrow.DeleteJSON("/api/tokens/1"), 403, "revoking a token")

	account := tokenOf(t, client, boss, "account")
	for _, body := range []object{
		{"email": "attacker@example.com"},
		{"email": "attacker@example.com", "current_password": "a guess"},
	} {
		expect(t, account.PatchJSON("/api/profile", body), 422, "a new address without the password")
	}
	expect(t, account.PatchJSON("/api/profile", object{"email": "new@example.com", "current_password": password}), 200, "a new address with the password")
}

func TestANewPasswordEndsEveryToken(t *testing.T) {
	const fresh = "Another-Secret-2"
	for name, change := range map[string]func(*laraveltest.Client, models.User){
		"changed": func(client *laraveltest.Client, user models.User) {
			expect(t, client.ActingAs(&user).PutJSON("/api/profile/password", object{
				"current_password": password, "password": fresh, "password_confirmation": fresh,
			}), 204, "changing the password")
		},
		"reset": func(client *laraveltest.Client, user models.User) {
			emails := mailtest.New(client)
			expect(t, client.PostJSON("/passwords/links", object{"email": user.Email}), 202, "asking for a link")
			link, err := url.Parse(emails.Queued[auth.ResetPasswordEmail]()[0].Mailable.URL)
			if err != nil {
				t.Fatal(err)
			}
			expect(t, client.PostJSON("/passwords/reset", object{
				"email": user.Email, "token": path.Base(link.Path), "password": fresh, "password_confirmation": fresh,
			}), 204, "resetting the password")
		},
	} {
		client := tests.New(t)
		user := client.Create(factories.User)
		stolen := tokenOf(t, client, user, "tickets:read")
		expect(t, stolen.GetJSON("/api/tickets"), 200, "the token before")
		change(client, user)
		expect(t, stolen.GetJSON("/api/tickets"), 401, "the token after the password was "+name)
	}
}

// slowGateway counts how often a card is charged.
type slowGateway struct{ charges atomic.Int32 }

func (g *slowGateway) Charge(context.Context, string, string, numeric.Decimal, string) (string, error) {
	time.Sleep(30 * time.Millisecond)

	return fmt.Sprintf("txn_%d", g.charges.Add(1)), nil
}

// parallel boots the application with a database in a file. The one that
// tests.New makes is a single transaction, which requests at once cannot share.
func parallel(t *testing.T, more ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	env := maps.Clone(tests.Env)
	env["DATABASE_URL"] = "sqlite:" + filepath.Join(t.TempDir(), "test.sqlite")
	client := laraveltest.New(t, bootstrap.Options(), append(more, laraveltest.Env(env))...)
	if migrated := client.Command("migrate --force"); migrated.Err != nil {
		t.Fatal(migrated.Err)
	}

	return client
}

func TestAnInvoiceIsChargedOnce(t *testing.T) {
	for name, key := range map[string]func(int) string{
		"one key":             func(int) string { return "attempt" },
		"a key for each time": func(i int) string { return fmt.Sprint("attempt-", i) },
	} {
		client := parallel(t)
		gateway := new(slowGateway)
		services.From(client.Context()).Billing = billing.NewClient(gateway)
		clerk := client.Create(factories.User, with(models.RoleBilling, false))
		invoice := client.Create(factories.Invoice.For(client.Create(factories.Customer)))
		target := "/api/invoices/" + invoice.ID.String() + "/payments"
		in := client.ActingAs(&clerk)

		var all sync.WaitGroup
		for i := range 12 {
			all.Go(func() {
				res := in.WithHeader("Idempotency-Key", key(i)).PostJSON(target, object{"token": "tok_visa"})
				if res.Status != http.StatusCreated && res.Status != http.StatusConflict {
					t.Errorf("%s: %d: %s (%v)", name, res.Status, res.Body, res.Cause)
				}
			})
		}
		all.Wait()
		if got := gateway.charges.Load(); got != 1 {
			t.Errorf("%s: the card was charged %d times", name, got)
		}
	}
}

func TestAPaymentSentAgainGetsTheFirstAnswer(t *testing.T) {
	client := tests.New(t)
	clerk := client.Create(factories.User, with(models.RoleBilling, false))
	invoice := client.Create(factories.Invoice.For(client.Create(factories.Customer)))
	pay := func(key string) *webtest.Response {
		return client.ActingAs(&clerk).WithHeader("Idempotency-Key", key).
			PostJSON("/api/invoices/"+invoice.ID.String()+"/payments", object{"token": "tok_visa"})
	}

	first := pay("a")
	expect(t, first, 201, "the payment")
	again := pay("a")
	expect(t, again, 201, "the same again")
	if first.Body != again.Body {
		t.Errorf("the second answer differs:\n%s\n%s", first.Body, again.Body)
	}
	expect(t, pay("b"), 409, "a payment of its own")
}

func TestAnAnswerHoldsOnlyWhatTheTokenMayRead(t *testing.T) {
	client := tests.New(t)
	agent := client.Create(factories.User, with(models.RoleAgent, false))
	clerk := client.Create(factories.User, with(models.RoleBilling, false))
	customer := client.Create(factories.Customer)
	ticket := client.Create(factories.Ticket.For(customer))
	invoice := client.Create(factories.Invoice.For(customer))
	at := "/api/customers/" + customer.ID.String()
	statement := at + "/statement?from=2026-01-01&until=2036-01-01"

	for name, in := range map[string]*laraveltest.Client{
		"an agent":                     client.ActingAs(&agent),
		"an agent's narrow token":      tokenOf(t, client, agent, "customers:read"),
		"a billing token without them": tokenOf(t, client, clerk, "customers:read"),
	} {
		for _, include := range []string{"invoices", "hasInvoices", "invoicesCount", "invoicesExists", "largestInvoice"} {
			expect(t, in.GetJSON("/api/customers?include="+include), 400, name+" includes "+include)
		}
		expect(t, in.GetJSON(statement), 403, name+" reads the statement")
	}
	billing := tokenOf(t, client, clerk, "customers:read", "billing:read")
	expect(t, billing.GetJSON("/api/customers?include=invoices"), 200, "billing includes invoices")
	expect(t, billing.GetJSON(statement), 200, "billing reads the statement")

	narrow := tokenOf(t, client, agent, "customers:read")
	for _, include := range []string{"tickets", "ticketsCount", "ticketsExists", "latestTicket"} {
		expect(t, narrow.GetJSON("/api/customers?include="+include), 400, "a token for customers includes "+include)
	}
	hides(t, narrow.GetJSON(at), ticket.Subject, "tickets_count")
	client.Create(factories.Team)
	hides(t, tokenOf(t, client, agent, "teams:read").GetJSON("/api/teams"), "tickets_count")

	tickets := tokenOf(t, client, agent, "tickets:read")
	hides(t, tickets.GetJSON(fmt.Sprint("/api/tickets/", ticket.ID)), customer.Email)
	expect(t, tickets.GetJSON("/api/tickets?include=customer"), 400, "a token for tickets includes the customer")
	hides(t, tokenOf(t, client, clerk, "billing:read").GetJSON("/api/invoices/"+invoice.ID.String()), customer.Email)
}

func TestSearchFindsOnlyWhatTheTokenMayRead(t *testing.T) {
	client := tests.New(t)
	agent := client.Create(factories.User, with(models.RoleAgent, false))
	client.Create(factories.Ticket.For(client.Create(factories.Customer, func(customer *models.Customer) { customer.Name = "Secret Bakery" })),
		func(ticket *models.Ticket) { ticket.Subject = "A secret printer" })
	client.Create(factories.Article.For(agent), func(article *models.Article) { article.Title = "A secret draft" })

	expect(t, tokenOf(t, client, agent, "devices:read").GetJSON("/api/search?q=secret"), 403, "a token for devices searches")
	tickets := tokenOf(t, client, agent, "tickets:read")
	hides(t, tickets.GetJSON("/api/search?q=secret"), "Secret Bakery", "A secret draft")
	expect(t, tickets.GetJSON("/api/search?q=secret&types[]=customer"), 403, "a token for tickets searches customers")
	hides(t, tokenOf(t, client, agent, "customers:read").GetJSON("/api/search?q=secret"), "A secret printer")
}

func TestATokenThatReadsCannotWrite(t *testing.T) {
	client := tests.New(t)
	boss := client.Create(factories.User, with(models.RoleSupervisor, true))
	team := client.Create(factories.Team)

	expect(t, tokenOf(t, client, boss, "tickets:read").PostJSON("/api/tags", object{"name": "new", "color": "#ff0000"}), 403, "reading tickets makes a tag")
	devices := tokenOf(t, client, boss, "devices:read")
	expect(t, devices.GetJSON("/api/teams/"+team.Slug+"/comments"), 403, "reading devices reads comments")
	expect(t, tokenOf(t, client, boss, "teams:read").GetJSON("/api/teams/"+team.Slug+"/comments"), 403, "reading teams reads comments")
	expect(t, tokenOf(t, client, boss, "teams:read").PatchJSON("/api/teams/"+team.Slug, object{"name": "Mine"}), 403, "reading teams changes one")
}

func TestTheAuthorOfAnArticleIsANameToTheWorld(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, with(models.RoleSupervisor, true))
	customer := client.Create(factories.User, with(models.RoleCustomer, false))
	article := client.Create(factories.Article.For(author).State(factories.Published))
	draft := client.Create(factories.Article.For(author))

	res := client.GetJSON("/api/articles/" + article.Slug)
	expect(t, res, 200, "the article")
	hides(t, res, author.Email, `"role"`, `"admin"`, "suspended_at", "email_verified_at", "preferences", "timezone")

	expect(t, client.ActingAs(&customer).GetJSON("/api/articles/"+draft.Slug), 404, "a customer reads a draft")
	expect(t, tokenOf(t, client, author, "devices:read").GetJSON("/api/articles/"+draft.Slug), 404, "a token for devices reads a draft")
}

func TestAnApprovalIsSpentOnceByWhoeverGotIt(t *testing.T) {
	client := tests.New(t)
	fake := aitest.New(client).PreventStrayPrompts()
	first := client.Create(factories.User, with(models.RoleTechnician, false))
	second := client.Create(factories.User, with(models.RoleTechnician, false))

	fake.Respond(aitest.Reply{}.CallWithID("call_1", "order_part", agents.PartOrder{Serial: "RT-1000", Part: "power supply"}))
	var asked struct {
		Token string `json:"approval_token"`
	}
	decode(t, client.ActingAs(&first).PostJSON("/api/framework/repairs", object{"problem": "It is broken."}), &asked)
	decide := func(user *models.User) *webtest.Response {
		fake.Respond(aitest.Text("It is ordered."))

		return client.ActingAs(user).PostJSON("/api/framework/repairs/decisions",
			object{"approval_token": asked.Token, "decisions": object{"call_1": true}})
	}
	expect(t, decide(&second), 409, "another technician approves")
	expect(t, decide(&first), 200, "the technician approves")
	expect(t, decide(&first), 409, "the technician approves again")
}

// The agent may ask for a second part once it has the first.
func TestEachApprovalOfAConversationWorks(t *testing.T) {
	client := tests.New(t)
	fake := aitest.New(client).PreventStrayPrompts()
	technician := client.Create(factories.User, with(models.RoleTechnician, false))
	in := client.ActingAs(&technician)
	order := func(call string) {
		fake.Respond(aitest.Reply{}.CallWithID(call, "order_part", agents.PartOrder{Serial: "RT-1000", Part: "fan"}))
	}
	var asked struct {
		Token string `json:"approval_token"`
	}

	order("part_1")
	decode(t, in.PostJSON("/api/framework/repairs", object{"problem": "It is hot."}), &asked)
	order("part_2")
	first := in.PostJSON("/api/framework/repairs/decisions", object{"approval_token": asked.Token, "decisions": object{"part_1": true}})
	expect(t, first, 200, "the first part")
	decode(t, first, &asked)
	fake.Respond(aitest.Text("Both are ordered."))
	expect(t, in.PostJSON("/api/framework/repairs/decisions", object{"approval_token": asked.Token, "decisions": object{"part_2": true}}), 200, "the second part")
}

func TestSmallHoles(t *testing.T) {
	client := tests.New(t)
	technician := client.Create(factories.User, with(models.RoleTechnician, false))
	customer := client.Create(factories.Customer)
	in := client.ActingAs(&technician)

	for range 120 {
		client.Create(factories.Device)
	}
	var page struct {
		Data []object `json:"data"`
	}
	decode(t, in.PostJSON("/api/v2/devices/lookup", object{"per_page": 100_000}), &page)
	if len(page.Data) > 100 {
		t.Errorf("the lookup answers with %d devices at once", len(page.Data))
	}
	expect(t, in.PostJSON("/api/v2/devices/lookup", object{"terms": make([]string, 50)}), 422, "fifty terms")

	expect(t, in.PostJSON("/api/tickets/import", []object{{"customer_email": customer.Email, "subject": "", "priority": 1}}), 422, "a ticket without a subject")
	expect(t, in.PostJSON("/api/tickets/import", []object{{"customer_email": customer.Email, "subject": "The printer is stuck", "body": "It hums.", "priority": 99999}}), 422, "a priority there is not")

	hides(t, client.GetJSON("/api/status/database"), "users")
}

func TestAPasswordCannotBeGuessedForLong(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.NewBrowser().ActingAs(&user)
	for name, guess := range map[string]func() *webtest.Response{
		"PUT /api/profile/password": func() *webtest.Response {
			return browser.PutJSON("/api/profile/password", object{"current_password": "a guess"})
		},
		"PATCH /api/profile": func() *webtest.Response {
			return browser.PatchJSON("/api/profile", object{"email": "a@example.com", "current_password": "a guess"})
		},
		"POST /auth/confirm-password": func() *webtest.Response {
			return browser.PostJSON("/auth/confirm-password", object{"password": "a guess"})
		},
	} {
		stopped := false
		for range 30 {
			stopped = stopped || guess().Status == http.StatusTooManyRequests
		}
		if !stopped {
			t.Errorf("%s takes 30 guesses in a minute", name)
		}
	}
}

func TestASuspendedAccountIsLeftWithNothingButTheDoor(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.NewBrowser()
	expect(t, browser.PostJSON("/auth/session", object{"email": user.Email, "password": password}), 200, "signing in")
	expect(t, browser.PostJSON("/auth/confirm-password", object{"password": password}), 204, "the password again")
	if err := model.Update(client.Context(), &user, db.Values{"suspended_at": client.Now()}); err != nil {
		t.Fatal(err)
	}

	expect(t, browser.PostJSON("/auth/confirm-password", object{"password": password}), 403, "the password, suspended")
	expect(t, browser.PostJSON("/auth/two-factor", nil), 403, "a second factor, suspended")
	expect(t, browser.PutJSON("/auth/two-factor/recovery-codes", nil), 403, "recovery codes, suspended")
	expect(t, browser.WithoutRedirects().Get("/login"), 200, "the page to sign in as somebody else")
	expect(t, browser.GetJSON("/auth/email/verify"), 401, "the session after that")
}

func TestASuspendedAccountIsAGuestWhereGuestsMayBe(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, with(models.RoleTechnician, false))
	course := client.Create(factories.Course)
	device := client.Create(factories.Device)
	if err := model.AttachWith(client.Context(), &course, map[any]db.Values{device.ID: {"position": 1}}, "devices"); err != nil {
		t.Fatal(err)
	}
	slot := client.Create(factories.Slot.For(course))
	draft := client.Create(factories.Article, func(article *models.Article) { article.Status = models.ArticleDraft })

	browser := client.NewBrowser()
	expect(t, browser.PostJSON("/auth/session", object{"email": user.Email, "password": password}), 200, "signing in")
	expect(t, browser.From("http://localhost/").GetJSON("/api/profile"), 200, "the session reaches the API")
	if err := model.Update(client.Context(), &user, db.Values{"suspended_at": client.Now()}); err != nil {
		t.Fatal(err)
	}
	for name, in := range map[string]*laraveltest.Client{
		"a session": browser.From("http://localhost/"),
		"a token":   tokenOf(t, client, user, "*"),
	} {
		shown := in.GetJSON("/api/v2/courses/" + course.Slug)
		expect(t, shown, 200, name+": the course")
		hides(t, shown, device.SerialNumber, "replacement_value")
		expect(t, in.GetJSON("/api/articles/"+draft.Slug), 404, name+": a draft")
		expect(t, in.PostJSON("/api/v2/bookings", object{
			"slot_id": slot.ID, "name": "Kim Vale", "email": "kim@example.com", "email_again": "kim@example.com", "seats": 1,
		}), 201, name+": a booking")
		client.AssertDatabaseMissing("bookings", db.Values{"user_id": user.ID})
	}
}

func TestARecoveryCodeWorksOnceForWhoeverIsFirst(t *testing.T) {
	client := parallel(t)
	credentials, err := auth.GenerateTwoFactorCredentials(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User, func(user *models.User) { user.TwoFactor = new(crypt.NewEncrypted(credentials)) })
	var browsers []*laraveltest.Client
	for range 5 {
		browser := client.NewBrowser()
		expect(t, browser.PostJSON("/auth/session", object{"email": user.Email, "password": password}), 200, "the password")
		browsers = append(browsers, browser)
	}
	var all sync.WaitGroup
	var in atomic.Int32
	for _, browser := range browsers {
		all.Go(func() {
			if browser.PostJSON("/auth/two-factor-challenge", object{"code": credentials.RecoveryCodes()[0]}).Status == http.StatusOK {
				in.Add(1)
			}
		})
	}
	all.Wait()
	if in.Load() != 1 {
		t.Errorf("one recovery code let %d browsers in", in.Load())
	}
}

func TestHoldingASlotNeedsAnAccount(t *testing.T) {
	client := tests.New(t)
	expect(t, client.PostJSON("/api/v2/slots/1/hold", nil), 401, "a guest holds a slot")
}

func TestOnlyStaffInASessionCanListen(t *testing.T) {
	// Without a server for it, Laravel lets nobody listen, whatever the token.
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb", "REVERB_APP_ID": "helpdesk", "REVERB_APP_KEY": "live-key", "REVERB_APP_SECRET": "live-secret",
		"REVERB_HOST": "live.example.com", "REVERB_PORT": "443", "REVERB_SCHEME": "https",
	}))
	agent, customer := client.Create(factories.User, with(models.RoleAgent, false)), client.Create(factories.User, with(models.RoleCustomer, false))
	ticket := client.Create(factories.Ticket.For(client.Create(factories.Customer)))
	join := object{"socket_id": "1234.5678", "channel_name": fmt.Sprint("private-tickets.", ticket.ID)}
	expect(t, client.ActingAs(&agent).PostJSON("/broadcasting/auth", join), 200, "the agent listens to a ticket")
	expect(t, client.ActingAs(&customer).PostJSON("/broadcasting/auth", join), 403, "a customer listens to a ticket")
	expect(t, tokenOf(t, client, agent, "devices:read").PostJSON("/broadcasting/auth", join), 403, "a token for devices listens to a ticket")
}

func TestTheSlowerLimitOfTheVerificationMailFillsUpAgain(t *testing.T) {
	client := tests.New(t).Freeze()
	user := client.Create(factories.User.State(factories.Unverified))
	sent := 0
	// One try each minute, for a day.
	for range 24 * 60 {
		if client.ActingAs(&user).PostJSON("/auth/email/verification-notification", nil).Status == 202 {
			sent++
		}
		client.Travel(time.Minute)
	}
	if sent != 19 {
		t.Errorf("%d mails in a day. Ten in a row and one every 2.4 hours are 19: change routes/web.go too.", sent)
	}
}

func TestADeviceGetsTheLeastItNeeds(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(user *models.User) { user.Email = "kim@example.com" })
	for name, test := range map[string]struct {
		scopes any
		want   []string
	}{
		"not said": {nil, []string{"devices:read"}},
		"none":     {[]string{}, []string{}},
		"twice":    {[]string{"loans", "account", "loans"}, []string{"account", "loans"}},
	} {
		body := object{"email": "Kim@Example.com", "password": password, "device_name": "phone"}
		if test.scopes != nil {
			body["scopes"] = test.scopes
		}
		res := client.NewBrowser().PostJSON("/api/v2/tokens", body)
		expect(t, res, 201, name)
		var got struct {
			Token  string
			Scopes []string
		}
		decode(t, res, &got)
		if got.Scopes == nil || !slices.Equal(got.Scopes, test.want) {
			t.Errorf("%s: may do %q", name, got.Scopes)
		}
		status := 403
		if slices.Contains(test.want, "account") {
			status = 200
		}
		expect(t, client.NewBrowser().WithToken(got.Token).GetJSON("/api/profile"), status, name+": the profile")
	}
}

func TestChoicesAreForgotten(t *testing.T) {
	browser := tests.New(t).NewBrowser()
	res := browser.PutJSON("/api/v2/preferences", object{"language": "nl"})
	expect(t, res, 200, "only a language")
	var got struct{ Contrast string }
	if decode(t, res, &got); got.Contrast != "normal" {
		t.Errorf("the contrast is %q", got.Contrast)
	}
	paths := map[string]string{}
	for _, cookie := range cookiesOf(res) {
		paths[cookie.Name] = cookie.Path
	}
	forgotten := 0
	for _, cookie := range cookiesOf(browser.DeleteJSON("/api/v2/preferences", nil)) {
		if path, set := paths[cookie.Name]; set && cookie.MaxAge < 0 && cookie.Path == path {
			forgotten++
		}
	}
	if forgotten != 2 {
		t.Errorf("a browser forgets %d of 2 cookies", forgotten)
	}
}

func TestNobodyBecomesTheScreens(t *testing.T) {
	client := tests.New(t)
	screen := client.WithHeader("X-Screen-Key", "desk-7")
	expect(t, client.NewBrowser().PostJSON("/api/v2/registrations", object{
		"name": "Somebody", "email": "desk@example.com", "password": "Correct-Horse-9", "handle": "newby", "born_on": "1990-05-17", "plan": "personal",
		"screen": true, "is_screen": true,
	}), 201, "somebody registers the address of the desk")
	agent := client.Create(factories.User)
	expect(t, tokenOf(t, client, agent, "account").PatchJSON("/api/profile", object{"timezone": "Europe/Lisbon", "screen": true, "is_screen": true}), 200, "the profile")

	hides(t, screen.GetJSON("/api/framework/screens/greeting"), "Somebody", agent.Name)
	expect(t, screen.GetJSON("/api/framework/screens/me"), 401, "the key without an account")

	desk := client.Create(factories.User, func(user *models.User) { user.Name, user.Screen = "Desk 7", true })
	expect(t, screen.GetJSON("/api/framework/screens/me"), 200, "the key with one")
	if err := model.Update(client.Context(), &desk, db.Values{"suspended_at": time.Now()}); err != nil {
		t.Fatal(err)
	}
	expect(t, screen.GetJSON("/api/framework/screens/me"), 401, "the key of a suspended account")
}

func TestNumbersThatDoNotFitAreRefused(t *testing.T) {
	client := tests.New(t)
	boss := client.Create(factories.User, with(models.RoleSupervisor, true))
	in := client.ActingAs(&boss).WithHeader("X-Screen-Key", "desk-7").WithHeader("Accept", "application/json")
	client.Create(factories.User, func(user *models.User) { user.Screen = true })
	deep := strings.Repeat("[", 100) + strings.Repeat("]", 100)
	for _, route := range []struct{ method, path, field string }{
		{"POST", "/api/tickets", "priority"},
		{"POST", "/api/customers", "credit_limit"},
		{"POST", "/api/v2/feedback", "score"},
		{"POST", "/api/v2/bookings", "seats"},
		{"PUT", "/api/framework/screens/desk7/heartbeat", "uptime"},
	} {
		for _, value := range []string{"1e999", "9223372036854775808", deep} {
			request, err := http.NewRequest(route.method, "http://example.com"+route.path, strings.NewReader(fmt.Sprintf(`{"%s":%s}`, route.field, value)))
			if err != nil {
				t.Fatal(err)
			}
			request.Header.Set("Content-Type", "application/json")
			if res := in.Do(request); res.Status >= 500 {
				t.Errorf("%s %s with %.20s: %d: %s", route.method, route.path, value, res.Status, res.Body)
			}
		}
	}
}

func cookiesOf(res *webtest.Response) []*http.Cookie {
	return (&http.Response{Header: res.Header}).Cookies()
}

func TestATokenForTicketsLeavesArticlesAlone(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	agent := client.Create(factories.User, with(models.RoleAgent, false))
	article := client.Create(factories.Article.For(agent).State(factories.Published))
	res := client.ActingAs(&agent).Upload("/api/articles/"+article.Slug+"/cover", url.Values{"alt": {"A key"}}, webtest.FakeImage("image", "key.png", 400, 300))
	expect(t, res, 201, "a cover")
	cover, err := model.Query[models.Attachment]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	at := "/api/attachments/" + cover.ID.String()
	expect(t, tokenOf(t, client, agent, "tickets:write").DeleteJSON(at, nil), 403, "a token for tickets deletes a cover")
	expect(t, tokenOf(t, client, agent, "tickets:write", "articles:write").DeleteJSON(at, nil), 204, "a token for both")
}

func TestGuessesForOneAddressCountTogether(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(user *models.User) { user.Email = "kim@example.com" })
	guess := object{"email": "kim@example.com", "password": "a guess", "device": "x", "device_name": "x"}
	taken := 0
	for range 10 {
		for _, target := range []string{"/api/v2/tokens", "/api/tokens", "/auth/session"} {
			if client.NewBrowser().PostJSON(target, guess).Status != http.StatusTooManyRequests {
				taken++
			}
		}
	}
	if taken != 3 {
		t.Errorf("one account can be guessed %d times a minute", taken)
	}
}

func TestGuessesFromOneNetworkCountTogether(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(user *models.User) { user.Email = "kim@example.com" })
	from := func(ip, target, email, password string) int {
		return client.NewBrowser().WithIP(ip).PostJSON(target, object{"email": email, "password": password, "device": "x", "device_name": "x"}).Status
	}
	taken := 0
	for i := range 45 {
		target := []string{"/api/v2/tokens", "/api/tokens", "/auth/session"}[i%3]
		if from(fmt.Sprintf("2001:db8::%x", i+1), target, fmt.Sprintf("nobody%d@example.com", i), "a guess") != http.StatusTooManyRequests {
			taken++
		}
		if i == 10 && from("2001:db8::ff", "/auth/session", "kim@example.com", "password") != http.StatusOK {
			t.Error("the right password is refused")
		}
	}
	if taken != 29 {
		t.Errorf("one network has %d guesses a minute beside the right one", taken)
	}
	if status := from("2001:db8:0:1::1", "/auth/session", "kim@example.com", "password"); status != http.StatusOK {
		t.Errorf("another network gets a %d", status)
	}
}

func TestOddQueriesOfListsAreRefused(t *testing.T) {
	client := tests.New(t)
	boss := client.Create(factories.User, with(models.RoleSupervisor, true))
	maker := client.Create(factories.Maker)
	in := client.ActingAs(&boss)
	lists := []string{
		"/api/articles", "/api/tickets", "/api/customers", "/api/admin/users", "/api/tags", "/api/v2/courses",
		"/api/framework/makers", fmt.Sprintf("/api/framework/makers/%d", maker.ID),
	}
	for _, list := range lists {
		for _, query := range []string{
			"fields[x]=a", "fields[x]=a,b&fields[y]=c", "fields[x][]=a", "fields=nope", "fields[]=nope",
			"x[=1", "x]=1", "[=1", "[]=1", "fields[=1", "filter[=1", "x[10001]=1", "x" + strings.Repeat("[a]", 40) + "=1",
		} {
			expect(t, in.GetJSON(list+"?"+query), 400, list+"?"+query)
		}
		for _, query := range []string{"fields=", "fields[x]=", "fields[x][y]=a", "fields[tags]=", "fields[makers]=", "fields[makers]=,", "fields=,", "fields=a,x.b", "fields=x.a|b", "fields=.", "fields=x.", "fields[makers]=*", "fields[tags]=*", "fields[tags][0][a]=b", "sort[]=a", "sort[a]=b", "include[]=a", "include[a]=b", "filter=1", "a=1&a[b]=2"} {
			if answer := in.GetJSON(list + "?" + query); answer.Status >= 500 {
				t.Errorf("%s?%s: %d", list, query, answer.Status)
			}
		}
	}
}

func TestSlackWithoutASecretIsRefused(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SLACK_SIGNING_SECRET": ""}))
	expect(t, client.Post("/api/framework/slack/interactions", url.Values{"payload": {"{}"}}), 401, "a button")
}

func TestBytesThatAreNoTextAreRefused(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	boss := client.Create(factories.User, with(models.RoleSupervisor, true))
	in := client.ActingAs(&boss)
	for _, target := range []string{
		"/api/admin/users?sort=%ff", "/api/articles?sort=%ff", "/api/customers?sort=%ff", "/api/tags?sort=%ff", "/api/tickets?sort=%ff",
		"/api/tickets?include=%ff", "/api/tickets?filter[%ff]=1", "/api/v2/courses?where[stage]=%ff",
	} {
		expect(t, in.GetJSON(target), 400, target)
	}
	expect(t, in.GetJSON("/api/v2/%ff"), 404, "a path that is not UTF-8")
	expect(t, in.WithHeader("Helpdesk-Version", "\xff").GetJSON("/api/v2/courses"), 400, "a version that is not UTF-8")

	form := url.Values{"score": {"8"}, "course[on]": {"2026-01-01"}, "consent": {"on"}, "answers[pace]": {"\xff"}}
	expect(t, client.NewBrowser().WithHeader("Accept", "application/json").Post("/api/v2/feedback", form), 400, "a form that is not UTF-8")
	article := client.Create(factories.Article.For(boss).State(factories.Published))
	expect(t, in.Upload("/api/articles/"+article.Slug+"/cover", url.Values{"alt": {"\xff"}}, webtest.FakeImage("image", "key.png", 400, 300)), 400, "a field beside a file")
	client.Create(factories.Ticket)
	expect(t, in.Upload("/api/tickets/1/attachments", nil, webtest.FakeImage("files[]", "k\xff.png", 40, 40)), 400, "the name of a file")
	technician, device := client.Create(factories.User, with(models.RoleTechnician, false)), client.Create(factories.Device)
	expect(t, client.ActingAs(&technician).Upload("/api/v2/devices/"+device.ID.String()+"/photo", nil,
		webtest.FakeImage("photo", "all.png", 40, 40), webtest.FakeImage("details[]", "k\xff.png", 40, 40)), 400, "the name of a detail")
	client.AssertDatabaseEmpty("attachments")
	raw, err := http.NewRequest("POST", "http://example.com/api/framework/screens/mirror", strings.NewReader("\xff\xfe"))
	if err != nil {
		t.Fatal(err)
	}
	expect(t, client.Do(raw), 200, "the mirror")
	expect(t, client.NewBrowser().WithHeader("Cookie", "helpdesk_language=%ff").GetJSON("/api/v2/preferences"), 204, "a cookie that is not UTF-8")

	zero := "Correct-\x00Horse-9"
	expect(t, client.NewBrowser().PostJSON("/api/v2/registrations", object{
		"name": "New Member", "email": "new@example.com", "password": zero, "handle": "newby", "born_on": "1990-05-17", "plan": "personal",
	}), 422, "a new account")
	expect(t, in.PutJSON("/api/profile/password", object{"current_password": password, "password": zero, "password_confirmation": zero}), 422, "another password")
	res := client.NewBrowser().PostJSON("/passwords/reset", object{"token": "a token", "email": boss.Email, "password": zero, "password_confirmation": zero})
	expect(t, res, 422, "a password that was forgotten")
	if !strings.Contains(res.Body, "The password field format is invalid.") {
		t.Errorf("a password that was forgotten: %s", res.Body)
	}
	client.AssertDatabaseHas("users", db.Values{"id": boss.ID, "password": boss.Password})
}
