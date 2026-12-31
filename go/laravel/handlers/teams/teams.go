package teams

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/policies"
	"app/responses"
)

type StoreTeam struct {
	Name     string   `json:"name"`
	Email    *string  `json:"email"`
	Settings Settings `json:"settings"`
}

func (f *StoreTeam) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Bail, rule.Required, rule.Max(60), model.Unique[models.Team]().IgnoreCase(), rule.Func(freeSlug(""))),
		rule.Field(&f.Email, rule.Email),
	)
}

// freeSlug checks that the address made from a name is not that of another team.
func freeSlug(own string) func(context.Context, validation.Field) error {
	return func(ctx context.Context, field validation.Field) error {
		slug := str.Slug(field.String())
		if slug == "" {
			return field.Fail("The :attribute must have a letter or a digit.")
		}
		if slug == own {
			return nil
		}
		taken, err := model.Query[models.Team]().WhereEq("slug", slug).Exists(ctx)
		if err != nil {
			return err
		}
		if taken {
			return field.Fail("The :attribute has already been taken.")
		}

		return nil
	}
}

type Settings struct {
	AutoAssign bool              `json:"auto_assign"`
	MaxOpen    int               `json:"max_open"`
	Signatures map[string]string `json:"signatures"`
}

func (s *Settings) Rules() validation.Rules {
	return validation.For(s,
		rule.Field(&s.MaxOpen, rule.Between(0, 500), rule.When(s.AutoAssign, rule.Min(1))),
		rule.Field(&s.Signatures, rule.AllowedKeys("email", "phone", "web"), rule.Each(rule.Required, rule.Max(500))),
	)
}

func (s Settings) model() models.TeamSettings {
	return models.TeamSettings{AutoAssign: s.AutoAssign, MaxOpen: s.MaxOpen, SignatureFor: s.Signatures}
}

type UpdateTeam struct {
	Name     validation.Sometimes[string]   `json:"name"`
	Email    validation.Sometimes[*string]  `json:"email"`
	Settings validation.Sometimes[Settings] `json:"settings"`
}

func (f *UpdateTeam) Rules(r *web.Request) (validation.Rules, error) {
	team, err := model.FromRoute[models.Team](r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Bail, rule.Required, rule.Max(60), model.Unique[models.Team]().Ignore(team).IgnoreCase(), rule.Func(freeSlug(team.Slug))),
		rule.Field(&f.Email, rule.Email),
	), nil
}

func Index(r *web.Request) *web.Response {
	query := model.Query[models.Team]().WithCount("members")
	if accounts.CanRead(r, "tickets") {
		query = query.WithCount("tickets")
	}
	teams, err := query.OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return responses.List(teams)
}

// Show finds a team by its slug.
func Show(r *web.Request) *web.Response {
	team, err := model.Query[models.Team]().With("members", "service_level").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return responses.Data(team)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Administer()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreTeam]()
	if err != nil {
		return web.Fail(err)
	}

	team := models.Team{
		Name:     form.Name,
		Slug:     str.Slug(form.Name),
		Email:    form.Email,
		Settings: db.NewJSON(form.Settings.model()),
	}
	if err := model.Create(r, &team); err != nil {
		return web.Fail(responses.Taken(r, err, "name"))
	}

	return responses.Data(team).WithStatus(201)
}

// Update keeps the slug of a team when its name changes, because others link to it.
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Administer()); err != nil {
		return web.Fail(err)
	}

	team, err := model.FromRoute[models.Team](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateTeam]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{"name": form.Name, "email": form.Email}
	if settings, sent := form.Settings.Get(); sent {
		values["settings"] = db.NewJSON(settings.model())
	}
	if err := model.Update(r, &team, values); err != nil {
		return web.Fail(responses.Taken(r, err, "name"))
	}

	return responses.Data(team)
}

// Comments lists what was said lately on any of the team's tickets.
func Comments(r *web.Request) *web.Response {
	team, err := model.FromRoute[models.Team](r)
	if err != nil {
		return web.Fail(err)
	}

	comments, err := model.Related[models.Comment](&team, "comments").
		With("ticket").
		Latest("comments.id").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(comments)
}
