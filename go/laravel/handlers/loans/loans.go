package loans

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
)

type request struct {
	DeviceID    string    `json:"device_id"`
	Borrower    string    `json:"borrower"`
	Contact     string    `json:"contact"`
	CourierCode string    `json:"courier_code"`
	Box         string    `json:"box_number"`
	Seal        string    `json:"seal"`
	StartsOn    date.Date `json:"starts_on"`
	DueOn       date.Date `json:"due_on"`
	InspectOn   string    `json:"inspect_on"`
	Insurance   int       `json:"insurance"`
	Excess      int       `json:"excess"`
	Terms       bool      `json:"terms"`
	Resale      bool      `json:"resale"`
	Handling    []string  `json:"handling"`
}

// A carrierCode checks that a code belongs to one of our carriers.
type carrierCode struct{ carrier string }

func (v carrierCode) Validate(_ context.Context, field validation.Field) error {
	if field.Empty() || strings.HasPrefix(field.String(), v.carrier) {
		return nil
	}

	return &validation.Failure{
		Rule:    "carrier_code",
		Message: "The :attribute must start with a carrier's code, such as :carrier.",
		Replace: map[string]string{"carrier": v.carrier},
	}
}

func (f *request) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DeviceID, rule.Bail, rule.Required, rule.UUID, model.Exists[models.Device]("id").Where("in_service", false).
			Message("That device cannot leave the helpdesk.")),
		rule.Field(&f.Borrower, rule.Required, rule.Min(3), rule.Func(func(_ context.Context, field validation.Field) error {
			if strings.EqualFold(field.String(), "private") {
				return field.Fail("The :attribute must be an organization.")
			}

			return nil
		})),
		rule.Field(&f.Contact, rule.Required, rule.Email, rule.Lowercase, rule.DoesntEndWith("@mail.example.com", "@webmail.example.com")),
		rule.Field(&f.CourierCode, rule.Required, rule.Uppercase, rule.AlphaNum, carrierCode{"VAN"}),
		rule.Field(&f.Box, rule.Required, rule.Digits(6), rule.NotRegex(`^0`)),
		rule.Field(&f.Seal, rule.DigitsBetween(4, 8), rule.EndsWith("0", "5")),
		rule.Field(&f.StartsOn, rule.Required, rule.TodayOrAfter),
		rule.Field(&f.DueOn, rule.Required, rule.After(&f.StartsOn), rule.Before(date.Date{Year: 2028, Month: time.January, Day: 1})),
		rule.Field(&f.InspectOn, rule.Date, rule.DateEquals(&f.StartsOn)),
		rule.Field(&f.Insurance, rule.Required, rule.MinDigits(4), rule.MaxDigits(9)),
		rule.Field(&f.Excess, rule.LTE(&f.Insurance), rule.MultipleOf(100)),
		rule.Field(&f.Terms, rule.Accepted),
		rule.Field(&f.Resale, rule.Declined),
		rule.Field(&f.Handling, rule.List, rule.Contains("padded"), rule.DoesntContain("fold")),
	)
}

// Store lends a device to one borrower at a time.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[request]()
	if err != nil {
		return web.Fail(err)
	}

	device, err := model.Find[models.Device](r, form.DeviceID)
	if err != nil {
		return web.Fail(err)
	}
	loan := models.Loan{
		Borrower:    form.Borrower,
		CourierCode: form.CourierCode,
		StartsOn:    form.StartsOn,
		DueOn:       form.DueOn,
	}
	model.Associate(&loan, &device)
	if err := db.Transaction(r, func(ctx context.Context) error {
		// The lock makes a second loan of the device wait for this one.
		if _, err := model.Query[models.Device]().LockForUpdate().Find(ctx, device.ID); err != nil {
			return err
		}
		other, err := model.Related[models.Loan](&device, "loans").
			Where("starts_on", "<=", loan.DueOn).
			Where("due_on", ">=", loan.StartsOn).
			OrderBy("starts_on").
			First(ctx)
		if err == nil {
			return web.Errorf(http.StatusConflict, "%s", lang.Get(ctx,
				"The device is on loan to :borrower until :date.", "borrower", other.Borrower, "date", other.DueOn.String()))
		}
		if !db.IsNotFound(err) {
			return err
		}

		return model.Create(ctx, &loan)
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("v2.loans.show", loan).WithStatus(303)
}

func Show(r *web.Request) *web.Response {
	loan, err := model.Query[models.Loan]().With(accounts.Readable(r, "device")...).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(loan)
}
