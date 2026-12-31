package makers

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	querybuilder "github.com/spatie/laravel-query-builder-go"

	"app/models"
	"app/queries"
)

// A Row holds the columns that were asked for.
type Row struct {
	ID        int64      `json:"id,omitzero"`
	Name      string     `json:"name,omitzero"`
	Country   string     `json:"country,omitzero"`
	FoundedOn *date.Date `json:"founded_on,omitzero"`
	Website   *string    `json:"website,omitzero"`
}

func Index(r *web.Request) *web.Response {
	input, err := queries.From(r, querybuilder.DefaultConfig(), "makers")
	if err != nil {
		return web.Fail(err)
	}

	query := querybuilder.For(model.Query[models.Maker](), input).
		AllowedFields("makers", "id", "name", "country", "founded_on", "website").
		AllowedFilters(
			querybuilder.EndsWith[models.Maker]("name"),
			querybuilder.Exact[models.Maker]("country").Delimiter("|"),
			querybuilder.Operator[models.Maker]("founded", "dynamic", "founded_on"),
			querybuilder.Exact[models.Maker]("closed_on").Nullable(),
			querybuilder.GroupAnd("search",
				querybuilder.Partial[models.Maker]("name"),
				querybuilder.Partial[models.Maker]("website"),
			),
		).
		AllowedSorts(querybuilder.FieldSort[models.Maker]("name", "sort_name"), querybuilder.FieldSort[models.Maker]("founded_on")).
		DefaultSorts(querybuilder.FieldSort[models.Maker]("name", "sort_name"))

	if len(input.Fields(querybuilder.DefaultConfig())) == 0 {
		whole, err := query.Build(r)
		if err != nil {
			return web.Fail(err)
		}
		makers, err := whole.SimplePaginate(r, r.Page(3))
		if err != nil {
			return web.Fail(err)
		}

		return web.JSON(makers.WithQueryString())
	}

	rows, err := query.Select(r)
	if err != nil {
		return web.Fail(err)
	}

	makers, err := rows.SimplePaginate[Row](r, r.Page(3))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(makers.WithQueryString())
}

// Show adds up what the helpdesk has of a maker.
func Show(r *web.Request) *web.Response {
	input, err := queries.From(r, querybuilder.DefaultConfig())
	if err != nil {
		return web.Fail(err)
	}
	maker, err := model.FromRoute[models.Maker](r)
	if err != nil {
		return web.Fail(err)
	}

	loaded, err := querybuilder.For(model.Query[models.Maker]().
		WithSum("devices", "replacement_value").
		WithAvg("devices", "dimensions_height_cm").
		WithMin("devices", "dimensions_width_cm").
		WithMax("devices", "dimensions_width_cm").
		WithExists("inspections").
		With("latest_inspection").
		WhereEq("id", maker.ID), input).
		AllowedIncludes(recentDevices()).
		IncludeRelations("devices", "deployed", "inspections").
		DefaultIncludes("deployed").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(loaded)
}

func recentDevices() querybuilder.Include[models.Maker] {
	return querybuilder.CustomInclude("recentDevices", func(q *model.Builder[models.Maker]) (*model.Builder[models.Maker], error) {
		return q.WithWhere("devices", func(devices *model.Builder[models.Device]) *model.Builder[models.Device] {
			return devices.WhereNotNull("purchased_on").Latest("purchased_on").Limit(1)
		}), nil
	})
}

// Devices lists what the helpdesk has of a maker.
func Devices(r *web.Request) *web.Response {
	maker, err := model.FromRoute[models.Maker](r)
	if err != nil {
		return web.Fail(err)
	}

	titles, err := titlesOf(r, maker)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(titles)
}

func titlesOf(ctx context.Context, maker models.Maker) ([]string, error) {
	return model.Related[models.Device](&maker, "deployed").Pluck[string](ctx, "name")
}
