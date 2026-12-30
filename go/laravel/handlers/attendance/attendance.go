package attendance

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type Row struct {
	Course   string  `json:"course"`
	Bookings int     `json:"bookings"`
	Seats    int     `json:"seats"`
	Share    float64 `json:"share"`
}

// Index counts the places that were sold for each course, straight from the tables.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, func(_ context.Context, user *models.User) error {
		if user.Role != models.RoleTechnician {
			return auth.DenyWithStatus(http.StatusPaymentRequired)
		}

		return nil
	}); err != nil {
		return web.Fail(err)
	}

	rows, err := db.Table("bookings").
		Join("slots", "slots.id", "=", "bookings.slot_id").
		Join("courses", "courses.id", "=", "slots.course_id").
		WhereEq("bookings.status", models.BookingConfirmed).
		Select("courses.title as course").
		SelectRaw("count(*) as bookings, sum(seats) as seats, avg(seats * 1.0 / capacity) as share").
		GroupBy("courses.id", "courses.title").
		OrderBy("courses.id").
		Paginate[Row](r, r.Page(5))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(rows)
}

// Forecast asks the reporting service, which can be slow.
func Forecast(r *web.Request) *web.Response {
	expected, err := task.Timeout(r, 40*time.Millisecond, func(ctx context.Context) (int, error) {
		return 1200, task.Sleep(ctx, services.From(r).ReportDelay)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]int{"expected": expected})
}

// Rebuild has no limit of its own, so the one of the route applies.
func Rebuild(r *web.Request) *web.Response {
	if err := task.Sleep(r, services.From(r).ReportDelay); err != nil {
		return web.Fail(err)
	}

	return web.JSON(true)
}
