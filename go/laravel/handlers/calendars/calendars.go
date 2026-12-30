package calendars

import (
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type day struct {
	On      date.Date `json:"on"`
	Courses []string  `json:"courses"`
}

// Show lists the courses that start in a year, or in one month of it.
func Show(r *web.Request) *web.Response {
	year := date.Now(r).Year()
	if asked := r.PathValue("year"); asked != "" {
		year, _ = strconv.Atoi(asked)
	}
	first, last := date.Date{Year: year, Month: time.January, Day: 1}, date.Date{Year: year, Month: time.December, Day: 31}
	if asked := r.PathValue("month"); asked != "" {
		month, err := strconv.Atoi(asked)
		if err != nil || month < 1 || month > 12 {
			return web.Abortf(http.StatusNotFound, "There is no month %s.", asked)
		}
		first = date.Date{Year: year, Month: time.Month(month), Day: 1}
		last = first.AddMonths(1).AddDays(-1)
	}

	courses, err := model.Query[models.Course]().
		Scope(models.AnnouncedCourses).
		WhereBetween("starts_on", first, last).
		OrderBy("starts_on").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	days := []day{}
	for _, course := range courses {
		if n := len(days); n > 0 && days[n-1].On == course.StartsOn {
			days[n-1].Courses = append(days[n-1].Courses, course.Title)
			continue
		}
		days = append(days, day{course.StartsOn, []string{course.Title}})
	}

	return web.JSON(days)
}
