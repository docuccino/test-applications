package users

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	querybuilder "github.com/spatie/laravel-query-builder-go"

	"app/models"
)

// Index pages through the people who work here.
func Index(r *web.Request) *web.Response {
	input, err := querybuilder.FromRequest(r.Request)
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

type UpdateRole struct {
	Role  models.Role `json:"role"`
	Admin bool        `json:"admin"`
}

func (f *UpdateRole) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleAgent, models.RoleSupervisor, models.RoleBilling)),
	)
}

func ChangeRole(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateRole]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &user, db.Values{"role": form.Role, "is_admin": form.Admin}); err != nil {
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
	if user.ID == models.CurrentUser(r).ID {
		return web.Abortf(http.StatusUnprocessableEntity, "You can't suspend yourself.")
	}

	if err := model.Update(r, &user, db.Values{"suspended_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
