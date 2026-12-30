package creditstatements

import (
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"
)

func monthOf(r *web.Request) (time.Time, error) {
	month, err := time.Parse("2006-01", r.PathValue("month"))
	if err != nil {
		// Deliberate: this is a 500, although the client is wrong. Documents have to
		// describe what an application answers when nobody thought of a case. A real
		// application answers a 404 or a 422 here.
		return month, err
	}

	now := date.Now(r)
	switch closes := month.AddDate(0, 1, 0); {
	case month.After(now):
		return month, web.Errorf(http.StatusNotFound, "%s has not begun.", month.Format("January"))
	case closes.After(now):
		return month, busy(http.StatusTooManyRequests, "This month is not over. Ask again later.")
	case closes.AddDate(0, 0, 3).After(now):
		return month, busy(http.StatusServiceUnavailable, "The bank is closing the month.")
	}

	return month, nil
}
