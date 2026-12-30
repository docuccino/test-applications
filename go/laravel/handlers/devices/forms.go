package devices

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func manageDevices(_ context.Context, user *models.User) error {
	if user.Role != models.RoleTechnician {
		return auth.Deny("Only technicians can change the devices.")
	}

	return nil
}

// Measured is shared by everything that has a size.
type Measured struct {
	HeightCm float64 `json:"height_cm"`
	WidthCm  float64 `json:"width_cm"`
}

func (m *Measured) Rules() validation.Rules {
	return validation.For(m,
		rule.Field(&m.HeightCm, rule.Required, rule.Between(0.1, 2000.0)).Label("height"),
		rule.Field(&m.WidthCm, rule.Required, rule.Between(0.1, 2000.0)).Label("width"),
	)
}

type StoreDevice struct {
	Measured

	MakerID          int64           `json:"maker_id"`
	SerialNumber     string          `json:"serial_number" transform:"uppercase"`
	Name             string          `json:"name"`
	Kind             models.Kind     `json:"kind"`
	ReplacementValue numeric.Decimal `json:"replacement_value"`
	Colors           []string        `json:"colors" transform:"lowercase"`
	Batch            *Batch          `json:"batch"`
	LeasedFrom       *string         `json:"leased_from"`
	Price            *int            `json:"price"`
	PurchasedOn      *date.Date      `json:"purchased_on"`
}

// A Batch numbers one of several devices that were made together.
type Batch struct {
	Number int `json:"number"`
	Of     int `json:"of"`
}

func (e *Batch) Rules() validation.Rules {
	return validation.For(e,
		rule.Field(&e.Number, rule.Required, rule.Min(1), rule.LTE(&e.Of)),
		rule.Field(&e.Of, rule.Required, rule.Max(500)),
	)
}

func (StoreDevice) Authorize(r *web.Request) error {
	return auth.Authorize(r, manageDevices)
}

func (f *StoreDevice) Rules(r *web.Request) (validation.Rules, error) {
	maker, err := model.Find[models.Maker](r, f.MakerID)
	if err != nil {
		return validation.Rules{}, &web.InputError{Fields: validation.Errors{{
			Field: "maker_id", Messages: []string{"The selected maker is unknown."},
		}}}
	}

	numbered := f.Kind == models.Phone || f.Kind == models.Monitor

	return validation.For(f,
		rule.Field(&f.SerialNumber, rule.Required, rule.Regex(`^\d{4}\.[A-Z0-9]{1,8}$`), model.Unique[models.Device]()),
		rule.Field(&f.Name, rule.Required, rule.String, rule.Max(120)),
		rule.Field(&f.Kind, rule.Required, rule.In(models.Router, models.Printer, models.Phone, models.Monitor)),
		rule.Field(&f.ReplacementValue, rule.Required, rule.DecimalBetween(0, 2), rule.Between(0, 1_000_000)),
		rule.Field(&f.Colors, rule.Max(5), rule.Each(rule.HexColor, rule.Distinct)),
		rule.Field(&f.Batch, rule.When(numbered, rule.Required), rule.When(!numbered, rule.Prohibited)),
		rule.Field(&f.LeasedFrom, rule.Filled, rule.Max(120)),
		rule.Field(&f.Price, rule.When(f.LeasedFrom != nil, rule.Missing.Message("A leased device has no price."))),
		rule.Field(&f.PurchasedOn, rule.After(maker.FoundedOn), rule.TodayOrBefore),
	), nil
}

func (f *StoreDevice) device() models.Device {
	return models.Device{
		MakerID:          f.MakerID,
		SerialNumber:     f.SerialNumber,
		Name:             f.Name,
		Kind:             f.Kind,
		Dimensions:       models.Dimensions(f.Measured),
		ReplacementValue: f.ReplacementValue,
		Colors:           f.Colors,
		PurchasedOn:      f.PurchasedOn,
	}
}

type UpdateDevice struct {
	Name             validation.Sometimes[string]          `json:"name"`
	StoreroomID      validation.Sometimes[*string]         `json:"storeroom_id"`
	PurchasedOn      validation.Sometimes[*date.Date]      `json:"purchased_on"`
	ReplacementValue validation.Sometimes[numeric.Decimal] `json:"replacement_value"`
}

func (UpdateDevice) Authorize(r *web.Request) error {
	return auth.Authorize(r, manageDevices)
}

func (f *UpdateDevice) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.StoreroomID, rule.ULID, model.Exists[models.Storeroom]("id")),
		rule.Field(&f.PurchasedOn, rule.BeforeOrEqual(date.Date{Year: 2099, Month: time.December, Day: 31})),
		rule.Field(&f.ReplacementValue, rule.Required, rule.DecimalBetween(0, 2), rule.Between(0, 1_000_000)),
	)
}

func size(d models.Dimensions) string {
	return fmt.Sprintf("%g × %g cm", d.HeightCm, d.WidthCm)
}

func paginationCursor(text string) (pagination.Cursor, error) {
	return pagination.ParseCursor(text)
}
