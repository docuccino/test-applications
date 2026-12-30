package training

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const groupSize = 15

// An Order is what a customer asks for.
type Order struct {
	Name, Email string
	Phone       string
	Seats       int
	User        *models.User
}

// Book sells places in a slot.
func Book(ctx context.Context, slot models.Slot, order Order) (*models.Booking, error) {
	now := date.Now(ctx)
	if slot.StartsAt.Before(now) {
		return nil, ErrPastSlot
	}
	if err := model.LoadMissing(ctx, &slot, "course"); err != nil {
		return nil, err
	}
	if slot.Course.Stage == models.StageClosed {
		return nil, ErrClosed
	}
	if order.Seats >= groupSize && now.Hour() < 10 {
		opens := time.Date(now.Year(), now.Month(), now.Day(), 10, 0, 0, 0, now.Location())
		return nil, &QuietPeriodError{Opens: opens.Sub(now)}
	}
	if holding, held, err := cache.Get[Holding](ctx, HoldKey(slot.ID)); err != nil {
		return nil, err
	} else if held && (order.User == nil || order.User.ID != holding.User) {
		return nil, &HeldError{Until: holding.Until}
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (*models.Booking, error) {
		// The lock makes a second order wait, which would count the same places otherwise.
		if _, err := models.Slots().LockForUpdate().Find(ctx, slot.ID); err != nil {
			return nil, err
		}
		if err := model.LoadSum(ctx, &slot, "bookings", "seats"); err != nil {
			return nil, err
		}
		remaining := slot.Capacity
		if slot.Taken != nil {
			remaining -= *slot.Taken
		}
		if remaining < order.Seats {
			return nil, &SoldOutError{Slot: slot, Remaining: remaining}
		}

		booking := &models.Booking{
			SlotID: slot.ID,
			Name:   order.Name,
			Email:  order.Email,
			Seats:  order.Seats,
			Status: models.BookingConfirmed,
		}
		if order.Phone != "" {
			booking.Phone = new(crypt.NewEncrypted(order.Phone))
		}
		if order.User != nil {
			booking.UserID = &order.User.ID
		}

		return booking, model.Create(ctx, booking)
	})
}
