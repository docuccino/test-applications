package users

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	querybuilder "github.com/spatie/laravel-query-builder-go"

	"app/accounts"
	"app/models"
	"app/queries"
)

// Index pages through the people who work here.
func Index(r *web.Request) *web.Response {
	input, err := queries.From(r, querybuilder.From(r))
	if err != nil {
		return web.Fail(err)
	}

	users, err := querybuilder.For(model.Query[models.User](), input).
		Config(querybuilder.From(r)).
		AllowedFilters(
			querybuilder.GroupOr("search", querybuilder.Partial[models.User]("name"), querybuilder.Partial[models.User]("email")),
			querybuilder.Exact[models.User]("role"),
			querybuilder.Exact[models.User]("admin", "is_admin"),
		).
		AllowedSorts(querybuilder.FieldSort[models.User]("name"), querybuilder.FieldSort[models.User]("email")).
		DefaultSorts(querybuilder.FieldSort[models.User]("id")).
		IncludeRelations("teams").
		Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users.WithQueryString())
}

// UpdateRole gives another role. Whoever administers still does, unless admin is sent too.
type UpdateRole struct {
	Role  models.Role `json:"role"`
	Admin *bool       `json:"admin"`
}

func (f *UpdateRole) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleAgent, models.RoleSupervisor, models.RoleBilling)),
	)
}

// ChangeRole leaves at least one administrator, because nobody can take the right
// from themselves.
func ChangeRole(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateRole]()
	if err != nil {
		return web.Fail(err)
	}

	values, self := db.Values{"role": form.Role}, models.CurrentUser(r)
	if form.Admin != nil {
		if user.ID == self.ID && !*form.Admin {
			return web.Invalid("admin", "You can't take this from yourself. Ask another administrator.")
		}
		values["is_admin"] = *form.Admin
	}
	// Two administrators could do this to each other at once.
	if err := accounts.IfUnchanged(r, self, func(ctx context.Context) error { return model.Update(ctx, &user, values) }); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}

// Suspend locks somebody out.
func Suspend(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	self := models.CurrentUser(r)
	if user.ID == self.ID {
		return web.Abortf(http.StatusUnprocessableEntity, "You can't suspend yourself.")
	}

	if err := accounts.IfUnchanged(r, self, func(ctx context.Context) error {
		return model.Update(ctx, &user, db.Values{"suspended_at": date.Now(ctx)})
	}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
