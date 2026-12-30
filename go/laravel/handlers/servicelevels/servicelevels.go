package servicelevels

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

type UpdateServiceLevel struct {
	FirstResponse int   `json:"first_response_minutes"`
	Resolution    *int  `json:"resolution_minutes"`
	BusinessHours *bool `json:"business_hours"`
}

func (UpdateServiceLevel) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.Administer())
}

func (f *UpdateServiceLevel) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FirstResponse, rule.Required, rule.Min(15), rule.MultipleOf(15)).Label("first response"),
		rule.Field(&f.Resolution, rule.GTE(&f.FirstResponse), rule.Max(43200)),
		rule.Field(&f.BusinessHours, rule.Present),
	)
}

func Show(r *web.Request) *web.Response {
	team, err := model.FromRoute[models.Team](r)
	if err != nil {
		return web.Fail(err)
	}

	level, err := model.Related[models.ServiceLevel](&team).First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(level)
}

// Update sets what a team promises. The first time, it answers with a 201.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateServiceLevel]()
	if err != nil {
		return web.Fail(err)
	}

	team, err := model.FromRoute[models.Team](r)
	if err != nil {
		return web.Fail(err)
	}

	level, created, err := model.UpdateOrCreate[models.ServiceLevel](r,
		db.Values{"team_id": team.ID},
		db.Values{
			"first_response_minutes": form.FirstResponse,
			"resolution_minutes":     form.Resolution,
			"business_hours":         form.BusinessHours == nil || *form.BusinessHours,
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	if created {
		return web.Created(level)
	}

	return web.JSON(level)
}
