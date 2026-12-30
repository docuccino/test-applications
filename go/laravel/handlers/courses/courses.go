package courses

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/cache"
	"go.laravel.com/model"
	"go.laravel.com/web"

	querybuilder "github.com/spatie/laravel-query-builder-go"

	"app/models"
)

// public names its parameters after the search page of the training site.
func public(c querybuilder.Config) querybuilder.Config {
	c.Parameters.Filter = "where"
	c.Parameters.Sort = "order_by"
	c.Parameters.Include = "with"
	c.Delimiter = "|"
	c.IgnoreUnknownFilters = true

	return c
}

func Index(r *web.Request) *web.Response {
	input, err := querybuilder.FromRequest(r.Request)
	if err != nil {
		return web.Fail(err)
	}

	courses, err := querybuilder.For(model.Query[models.Course]().Scope(models.AnnouncedCourses), input).
		Config(public(querybuilder.From(r))).
		AllowedFilters(
			querybuilder.CallbackFilter("stage", byStage).Default("open"),
			querybuilder.Partial[models.Course]("title").Ignore("any"),
		).
		AllowedSorts(querybuilder.FieldSort[models.Course]("starts", "starts_on"), querybuilder.FieldSort[models.Course]("id")).
		DefaultSorts(querybuilder.FieldSort[models.Course]("id")).
		AllowedIncludes(
			querybuilder.Relationship[models.Course]("topics"),
			querybuilder.Relationship[models.Course]("opening", "first_slot"),
			querybuilder.Aggregate[models.Course]("customers", "sum", "bookings", "seats"),
		).
		Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(courses.WithPath("/training"))
}

func Show(r *web.Request) *web.Response {
	query := model.Query[models.Course]().
		Scope(models.AnnouncedCourses).
		With("topics", "first_slot").
		WithCount("bookings")
	// What we own, and what it is worth, is nobody else's business.
	if user := models.CurrentUser(r); user != nil && user.IsStaff() {
		query = query.With("devices.maker")
	}
	course, err := query.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	etag := fmt.Sprintf(`W/"%s-%d"`, course.Slug, course.UpdatedAt.Unix())
	if strings.Contains(r.Header.Get("If-None-Match"), etag) {
		return web.NoContent().WithStatus(http.StatusNotModified).WithHeader("ETag", etag)
	}

	return web.JSON(course).WithHeader("ETag", etag)
}

// Flyer is a page other sites put in a frame.
func Flyer(r *web.Request) *web.Response {
	course, err := model.Query[models.Course]().Scope(models.AnnouncedCourses).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	// Deliberate: any site may put this page in a frame, so that the document has
	// a header that differs from the rest. The page has no buttons, so there is
	// nothing to trick a visitor into. A real application names the sites it trusts.
	return web.View("courses.flyer", course).
		WithHeader("Content-Security-Policy", "frame-ancestors *")
}

// Renumber numbers the devices again. Only one technician can do so at a time.
func Renumber(r *web.Request) *web.Response {
	course, err := model.Query[models.Course]().With("devices").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	err = cache.Lock("renumber:"+course.Slug, renumberFor).BlockRun(r, waitFor, func(ctx context.Context) error {
		for i, device := range course.Devices {
			if err := model.UpdateJoinRow(ctx, &course, device.ID, map[string]any{"position": (i + 1) * 10}, "devices"); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &course, "devices"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(course.Devices)
}
