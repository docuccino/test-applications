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
		return month, web.Errorf(http.StatusNotFound, "%q is not a month. Send one such as 2026-10.", r.PathValue("month"))
	}

	now := date.Now(r)
	switch closes := month.AddDate(0, 1, 0); {
	case month.After(now):
		return month, web.Errorf(http.StatusNotFound, "%s has not begun.", month.Format("January"))
	case closes.After(now):
		return month, busy(http.StatusTooManyRequests, "This month is not over. Ask again later.")
	case closes.AddDate(0, 0, 3).After(now):
		return month, busy(http.StatusServiceUnavailable, "The bank is closing the month. Ask again later.")
	}

	return month, nil
}
