package evidence_test

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
)

func passwords(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	emails := mailtest.New(client)
	client.Create(factories.User, asCustomer, named("Kim Vale", "kim@example.com"))

	forgot := r.on("POST", "/passwords/links")
	forgot.ok("a link is sent", client.NewBrowser(), 202, "/passwords/links", object{"email": "Kim@example.com"})
	forgot.send("nobody has this address", client.NewBrowser(), 202, "/passwords/links", object{"email": "who@example.com"})
	forgot.send("not an address", client.NewBrowser(), 422, "/passwords/links", object{"email": "kim"})
	forgot.send("empty body", client.NewBrowser(), 422, "/passwords/links", object{})
	forgot.flood(5, client.NewBrowser().WithIP("192.0.2.20"), "/passwords/links", object{"email": "kim@example.com"})

	mailed := emails.Queued[auth.ResetPasswordEmail]()
	if len(mailed) != 1 {
		t.Fatalf("%d mails were sent, not 1", len(mailed))
	}
	link, err := url.Parse(mailed[0].Mailable.URL)
	must(t, err)
	token := link.Path[len("/passwords/reset/"):]

	check := r.on("GET", "/passwords/reset/{token}")
	check.ok("still works", client.NewBrowser(), 200, link.RequestURI(), nil)
	check.send("no such link", client.NewBrowser(), 410, "/passwords/reset/nothing?email=kim@example.com", nil)

	reset := r.on("POST", "/passwords/reset")
	form := object{"token": token, "email": "kim@example.com", "password": "Correct-Horse-9", "password_confirmation": "Correct-Horse-9"}
	reset.send("another token", client.NewBrowser(), 422, "/passwords/reset", with(form, object{"token": "nothing"}))
	reset.send("weak and not repeated", client.NewBrowser(), 422, "/passwords/reset", with(form, object{"password": "horse"}))
	reset.send("empty body", client.NewBrowser(), 422, "/passwords/reset", object{})
	reset.ok("changed", client.NewBrowser(), 204, "/passwords/reset", form)
	reset.send("used before", client.NewBrowser(), 422, "/passwords/reset", form)
	check.send("used before", client.NewBrowser(), 410, link.RequestURI(), nil)
	reset.send("a password with a zero byte", client.NewBrowser(), 422, "/passwords/reset", with(form, object{"password": "Correct-\x00Horse-9", "password_confirmation": "Correct-\x00Horse-9"}))
}

func verification(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	emails := mailtest.New(client)
	customer := client.Create(factories.User.State(factories.Unverified), asCustomer, named("Kim Vale", "kim@example.com"))
	other := client.Create(factories.User, asCustomer)
	in := client.ActingAs(&customer)

	notice := r.on("GET", "/auth/email/verify")
	notice.ok("not yet", in, 200, "/auth/email/verify", nil)

	again := r.on("POST", "/auth/email/verification-notification")
	again.ok("sent", in, 202, "/auth/email/verification-notification", nil)
	again.send("verified already", client.ActingAs(&other), 204, "/auth/email/verification-notification", nil)

	mailed := emails.Queued[auth.VerificationEmail]()
	if len(mailed) != 1 {
		t.Fatalf("%d mails were sent, not 1", len(mailed))
	}
	link, err := url.Parse(mailed[0].Mailable.URL)
	must(t, err)

	verify := r.on("GET", "/auth/email/verify/{id}/{hash}")
	verify.send("changed link", in, 403, link.RequestURI()+"0", nil)
	verify.send("somebody else", client.ActingAs(&other), 403, link.RequestURI(), nil)
	verify.ok("verified", in, 200, link.RequestURI(), nil)
	verify.send("a second time", in, 200, link.RequestURI(), nil)
	client.TravelTo(opening.Add(2 * time.Hour))
	verify.send("too late", in, 403, link.RequestURI(), nil)
	client.TravelTo(opening)

	fresh := client.Create(factories.User.State(factories.Unverified), asCustomer)
	again.flood(3, client.ActingAs(&fresh), "/auth/email/verification-notification", nil)

	// Never too many in a minute, but more than the slower limit allows.
	patient := client.Create(factories.User.State(factories.Unverified), asCustomer)
	for range 5 {
		for range 2 {
			client.ActingAs(&patient).PostJSON("/auth/email/verification-notification", nil).AssertStatus(202)
		}
		client.Travel(2 * time.Minute)
	}
	again.send("too many in a row", client.ActingAs(&patient), 429, "/auth/email/verification-notification", nil)

	suspended := client.Create(factories.User.State(factories.Unverified), asCustomer, func(user *models.User) { user.SuspendedAt = new(client.Now()) })
	notice.send("suspended", client.ActingAs(&suspended), 403, "/auth/email/verify", nil)
	again.send("suspended", client.ActingAs(&suspended), 403, "/auth/email/verification-notification", nil)
	verify.send("suspended", client.ActingAs(&suspended), 403, link.RequestURI(), nil)
}

// signedIn is a browser that just gave the password, as [auth.RequirePassword] wants.
func signedIn(t *testing.T, client *laraveltest.Client, email string) *laraveltest.Client {
	t.Helper()
	browser := client.NewBrowser()
	browser.PostJSON("/auth/session", object{"email": email, "password": "password"}).AssertOK()
	browser.PostJSON("/auth/confirm-password", object{"password": "password"}).AssertNoContent()

	return browser
}

func twoFactors(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	client.Create(factories.User, asCustomer, named("Kim Vale", "kim@example.com"))
	in := signedIn(t, client, "kim@example.com")

	store := r.on("POST", "/auth/two-factor")
	secret := textAt(store.ok("begun", in, 201, "/auth/two-factor", nil), "secret")
	confirm := r.on("POST", "/auth/two-factor/confirm")
	confirm.send("wrong code", in, 422, "/auth/two-factor/confirm", object{"code": "000000"})
	confirm.ok("on", in, 200, "/auth/two-factor/confirm", object{"code": codeOf(t, secret, opening)})
	off := r.on("DELETE", "/auth/two-factor")
	off.ok("off", in, 204, "/auth/two-factor", nil)

	client.Create(factories.User, asCustomer, named("Lee Marsh", "lee@example.com"))
	late := signedIn(t, client, "lee@example.com")
	for range 4 {
		client.Travel(time.Hour)
		late.GetJSON("/auth/email/verify").AssertOK()
	}
	store.send("the password was too long ago", late, 423, "/auth/two-factor", nil)

	replace := r.on("PUT", "/auth/two-factor/recovery-codes")
	replace.send("the password was too long ago", late, 423, "/auth/two-factor/recovery-codes", nil)
	late.PostJSON("/auth/confirm-password", object{"password": "password"}).AssertNoContent()
	replace.send("no second factor", late, 409, "/auth/two-factor/recovery-codes", nil)

	codes := secured(t, client, "two@example.com").RecoveryCodes()
	least := object{"email": "two@example.com", "password": "password"}
	challenge := r.on("POST", "/auth/two-factor-challenge")
	in, again := client.NewBrowser(), client.NewBrowser()
	in.PostJSON("/auth/session", least).AssertOK()
	challenge.ok("with a recovery code", in, 200, "/auth/two-factor-challenge", object{"code": codes[0]})
	again.PostJSON("/auth/session", least).AssertOK()
	challenge.send("a recovery code a second time", again, 422, "/auth/two-factor-challenge", object{"code": codes[0]})
	in.PostJSON("/auth/confirm-password", object{"password": "password"}).AssertNoContent()
	replace.ok("replaced", in, 200, "/auth/two-factor/recovery-codes", nil)
	suspended := client.Create(factories.User, asCustomer, func(user *models.User) { user.SuspendedAt = new(client.Now()) })
	replace.send("suspended", client.ActingAs(&suspended), 403, "/auth/two-factor/recovery-codes", nil)
	challenge.given("with the login that still waits for a code").
		send("a recovery code that was replaced", again, 422, "/auth/two-factor-challenge", object{"code": codes[1]})
	store.send("suspended", client.ActingAs(&suspended), 403, "/auth/two-factor", nil)
	confirm.send("suspended", client.ActingAs(&suspended), 403, "/auth/two-factor/confirm", object{"code": "000000"})
	off.send("suspended", client.ActingAs(&suspended), 403, "/auth/two-factor", nil)
}

func webPages(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	client.Create(factories.Article, func(article *models.Article) {
		article.Title, article.Slug, article.Status = "Cancel your order", "cancel", models.ArticlePublished
	})
	client.Create(factories.Article, func(article *models.Article) {
		article.Title, article.Slug, article.Status = "Not ready", "draft", models.ArticleDraft
	})

	r.on("GET", "/up").ok("healthy", client, 200, "/up", nil)
	r.on("GET", "/plans").page("page", client, 200, "/plans")
	r.on("GET", "/contact").page("page", client, 200, "/contact")
	r.on("GET", "/pricing").page("moved", client, 301, "/pricing")
	help := r.on("GET", "/help/{article}")
	help.page("published", client, 200, "/help/cancel")
	help.page("draft", client, 404, "/help/draft")
	help.page("missing", client, 404, "/help/nothing")

	// A browser sends its forms without asking for JSON.
	contact := r.on("POST", "/contact")
	browser := client.NewBrowser()
	contact.submit("sent", browser, 303, "/contact", url.Values{"email": {"Kim@example.com"}, "message": {"Where is my order?"}})
	r.on("GET", "/contact").page("after sending", browser, 200, "/contact")
	contact.submit("nothing filled in", browser.From("/contact"), 302, "/contact", url.Values{"email": {"kim"}, "message": {" "}})
	r.on("GET", "/contact").page("after a mistake", browser, 200, "/contact")
	contact.send("nothing filled in, as JSON", browser, 422, "/contact", object{})
	contact.flood(8, browser, "/contact", object{})

	client.Create(factories.User, asCustomer, named("Kim Vale", "kim@example.com"))
	browser = client.NewBrowser()
	login, account := r.on("POST", "/login"), r.on("GET", "/account")
	account.page("a guest is sent to sign in", browser, 302, "/account")
	account.send("guest, as JSON", client.NewBrowser(), 401, "/account", nil)
	r.on("GET", "/login").page("page", browser, 200, "/login")
	login.submit("wrong password", browser.From("/login"), 302, "/login", url.Values{"email": {"kim@example.com"}, "password": {"guess"}})
	login.submit("on to the page that was asked for", browser.From("/login"), 302, "/login", url.Values{"email": {"kim@example.com"}, "password": {"password"}})
	account.page("signed in", browser, 200, "/account")
	login.flood(10, client.NewBrowser().WithIP("192.0.2.30"), "/login", object{})
	r.on("OPTIONS", "/plans").send("Laravel answers by itself", client, 200, "/plans", nil)
	page := r.on("GET", "/login")
	page.page("signed in already", browser, 302, "/login")
	login.submit("signed in already", browser, 302, "/login", url.Values{"email": {"kim@example.com"}, "password": {"password"}})
	suspended := client.Create(factories.User, asCustomer, func(user *models.User) { user.SuspendedAt = new(client.Now()) })
	page.page("signed in, but suspended", client.ActingAs(&suspended), 200, "/login")
}

// codeOf is what an authenticator application shows for a secret (RFC 6238).
func codeOf(t *testing.T, secret string, at time.Time) string {
	t.Helper()
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	must(t, err)
	mac := hmac.New(sha1.New, key)
	must(t, binary.Write(mac, binary.BigEndian, at.Unix()/30))
	sum := mac.Sum(nil)
	from := sum[len(sum)-1] & 0x0f

	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(sum[from:])&0x7fffffff)%1_000_000)
}
