package reports

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
)

type VolumeQuery struct {
	From  date.Date `json:"from"`
	Until date.Date `json:"until"`
	By    string    `json:"by"`
}

func (f *VolumeQuery) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.From, rule.Required),
		rule.Field(&f.Until, rule.AfterOrEqual(&f.From)),
		rule.Field(&f.By, rule.In("status", "channel")),
	)
}

// Count is how many tickets share a value.
type Count struct {
	Name    string `json:"name"`
	Tickets int    `json:"tickets"`
}

// Volume counts the tickets that came in since a day.
func Volume(r *web.Request) *web.Response {
	query := VolumeQuery{By: "status", Until: date.Today(r)}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}

	counts, err := db.Table("tickets").
		SelectRaw(query.By+" as name, count(*) as tickets").
		WhereNull("deleted_at").
		WhereDate("created_at", ">=", query.From).
		WhereDate("created_at", "<=", query.Until).
		GroupBy(query.By).
		OrderBy("name").
		Get[Count](r)
	if err != nil {
		return web.Fail(err)
	}

	return responses.List(counts)
}

// Workload shows how much everybody who works here still has to do.
func Workload(r *web.Request) *web.Response {
	agents, err := model.Query[models.User]().
		WhereGroup(models.Staff).
		WithCountWhere("assigned_tickets", models.Unfinished).
		OrderByCountDesc("assigned_tickets").
		OrderBy("id").
		Limit(10).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	workload := make([]struct {
		Agent string `json:"agent"`
		Open  int    `json:"open"`
	}, len(agents))
	for i, agent := range agents {
		workload[i].Agent = agent.Name
		workload[i].Open = *agent.AssignedTicketsCount
	}

	return web.JSON(workload)
}

// Satisfaction averages the ratings. Without ratings there is nothing to say.
func Satisfaction(r *web.Request) *web.Response {
	average, err := model.Query[models.Rating]().Has("ticket").Avg[*float64](r, "score")
	if err != nil {
		return web.Fail(err)
	}
	if average == nil {
		return web.NoContent()
	}

	count, err := model.Query[models.Rating]().Has("ticket").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"average": average, "ratings": count}).
		WithStatus(http.StatusOK).
		WithHeader("Cache-Control", "max-age=300, private")
}
