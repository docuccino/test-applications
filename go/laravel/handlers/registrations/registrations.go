package registrations

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/responses"
)

type Join struct {
	Name      string    `json:"name"`
	Email     string    `json:"email" transform:"lowercase"`
	Password  string    `json:"password"`
	Handle    string    `json:"handle"`
	BornOn    date.Date `json:"born_on"`
	Plan      string    `json:"plan"`
	Colleague *string   `json:"colleague"`
	Interest  []string  `json:"interests"`
}

var reserved = []string{"helpdesk", "support", "admin"}

func notReserved(_ context.Context, field validation.Field) error {
	if slices.Contains(reserved, strings.ToLower(field.String())) {
		return field.Fail("The :attribute is reserved.")
	}

	return nil
}

func (f *Join) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		// Deliberate: this tells anybody whether an address has an account, so that
		// the document has the usual 422 of a form. A real application answers the
		// same for every address and says the rest in the mail.
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Unique("users", "email")),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password, accounts.NoZeroByte),
		rule.Field(&f.Handle, rule.Required, rule.AlphaNum, rule.Between(3, 20), rule.Func(notReserved)),
		rule.Field(&f.BornOn, rule.Required, rule.BeforeToday),
		rule.Field(&f.Plan, rule.Required, rule.In("personal", "shared")),
		rule.Field(&f.Colleague, rule.When(f.Plan == "shared", rule.Required), rule.When(f.Plan != "shared", rule.Prohibited)),
		rule.Field(&f.Interest, rule.Max(3).Message("Pick at most :max interests."),
			rule.Each(rule.Required.Message("Interest #:position is empty."), rule.Alpha).Label("interest")),
	)
}

// Store signs somebody up. The form on the website checks each field as it is
// filled in.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Join]()
	if err != nil {
		return web.Fail(err)
	}

	password, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	user := models.User{Name: form.Name, Email: form.Email, Password: password, Role: models.RoleCustomer}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(responses.Taken(r, err, "email"))
	}

	// The account is there, with or without the mail, which can be sent again.
	if err := auth.SendVerificationLink(r, &user); err != nil {
		r.Report(err)
	}

	return web.Created(user)
}

// Community is for people who confirmed their address.
func Community(r *web.Request) *web.Response {
	if can, err := auth.Can(r, openCommunity); err != nil {
		return web.Fail(err)
	} else if !can {
		return web.Fail(auth.DenyAsNotFound())
	}

	return web.JSON([]string{"announcements", "ideas"})
}

func openCommunity(ctx context.Context, user *models.User) error {
	return auth.Allow(user.CreatedAt.Before(date.Now(ctx)))
}
