package bookings

import (
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/str"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/features"
	"app/models"
	"app/training"

	"go.laravel.com/feature"
)

type StoreBooking struct {
	SlotID     int64    `json:"slot_id"`
	Name       string   `json:"name"`
	Email      string   `json:"email" transform:"lowercase"`
	EmailAgain string   `json:"email_again" transform:"lowercase"`
	Phone      string   `json:"phone"`
	Seats      int      `json:"seats"`
	Company    *Company `json:"company"`
}

type Company struct {
	Name      string `json:"name"`
	StaffFrom int    `json:"staff_from"`
	StaffTo   int    `json:"staff_to"`
}

func (f *StoreBooking) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SlotID, rule.Required),
		rule.Field(&f.Name, rule.Required, rule.Between(2, 80)),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.EmailAgain, rule.Same(&f.Email)).Label("repeated email"),
		rule.Field(&f.Phone, rule.Regex(`^\+[0-9 ]{6,20}$`)),
		rule.Field(&f.Seats, rule.Required, rule.Between(1, 30)),
		rule.Field(&f.Company, rule.When(f.Seats > 20, rule.Required.Message("A group of more than 20 needs a company."))),
	)
}

func (c *Company) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Name, rule.Required),
		rule.Field(&c.StaffFrom, rule.Required, rule.Between(1, 100_000)),
		rule.Field(&c.StaffTo, rule.Required, rule.GTE(&c.StaffFrom), rule.Max(100_000)),
	)
}

// Store books places on a course. A customer who keeps being refused has to wait.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreBooking]()
	if err != nil {
		return web.Fail(err)
	}

	// With the address that the request comes from, or anybody could use up the
	// limit of somebody else.
	quota, err := rate.Attempt(r, "bookings:"+r.IPNetwork()+":"+form.Email, rate.PerHour(5))
	if err != nil {
		return web.Fail(err)
	}

	slot, err := models.Slots().Find(r, form.SlotID)
	if err != nil {
		return web.Fail(err)
	}
	booking, err := training.Book(r, slot, training.Order{
		Name:  form.Name,
		Email: form.Email,
		Phone: form.Phone,
		Seats: form.Seats,
		User:  models.CurrentUser(r),
	})
	if err != nil {
		return web.Fail(fmt.Errorf("booking %d seats: %w", form.Seats, err))
	}

	return web.Created(booking).
		WithHeader("X-Bookings-Left", fmt.Sprint(quota.Remaining)).
		WithHeader("Location", "/api/v2/bookings/"+booking.ID)
}

// Show reads a booking with the link that was mailed to the customer.
func Show(r *web.Request) *web.Response {
	booking, err := model.Query[models.Booking]().With("slot.course").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	masked := ""
	if booking.Phone != nil {
		masked = str.Mask(booking.Phone.Value, '*', 3)
	}

	return web.JSON(struct {
		models.Booking
		Phone string `json:"phone,omitempty"`
	}{booking, masked})
}

// Pass prints a booking. The kind of link decides how long it works.
func Pass(r *web.Request) *web.Response {
	booking, err := model.Query[models.Booking]().With("slot").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if booking.Status == models.BookingCancelled {
		return web.Abort(http.StatusGone)
	}
	layout, err := feature.Value(r, features.PassLayout)
	if err != nil {
		return web.Fail(err)
	}

	text := fmt.Sprintf("%d SEATS\n%s\n%s\n", booking.Seats, booking.Name, booking.Slot.StartsAt.UTC().Format(time.DateTime))
	if layout == "compact" {
		text = fmt.Sprintf("%d×%s\n", booking.Seats, booking.ID)
	}

	return web.Text(text).WithHeader("Content-Disposition", "inline")
}

// Links makes the links a customer can pass on.
func Links(r *web.Request) *web.Response {
	booking, err := model.FromRoute[models.Booking](r)
	if err != nil {
		return web.Fail(err)
	}
	if user := models.CurrentUser(r); booking.UserID == nil || *booking.UserID != user.ID {
		return web.Abort(http.StatusForbidden)
	}

	pass, err := urls.TemporarySignedRoute(r, "v2.bookings.pass", 48*time.Hour, booking)
	if err != nil {
		return web.Fail(err)
	}
	details, err := urls.SignedRoute(r, "v2.bookings.show", booking)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"pass":    map[string]any{"url": pass, "expires_at": date.Now(r).Add(48 * time.Hour).UTC()},
		"details": map[string]any{"url": details, "expires_at": nil},
	}).WithStatus(http.StatusCreated)
}

// Hold keeps a slot for one customer, who alone can book it for a while.
func Hold(r *web.Request) *web.Response {
	slot, err := models.Slots().FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	var minutes struct {
		Minutes int `json:"minutes"`
	}
	if err := r.BindInto(&minutes); err != nil {
		return web.Fail(err)
	}
	until, err := training.Hold(r, slot.ID, models.CurrentUser(r).ID, time.Duration(min(max(minutes.Minutes, 5), 15))*time.Minute)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(until.UTC()).WithStatus(http.StatusAccepted)
}
