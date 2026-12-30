package feature_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/accounts"
	"app/bootstrap"
	"app/database/factories"
	"app/models"
	"app/tests"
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
