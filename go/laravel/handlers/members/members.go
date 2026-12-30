package members

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

// Index lists who is in a team, with their role there.
func Index(r *web.Request) *web.Response {
	team, err := model.FromRoute[models.Team](r)
	if err != nil {
		return web.Fail(err)
	}

	members, err := model.Related[models.TeamMember](&team, "members").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(members)
}

// Store adds somebody who works here to a team.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Administer()); err != nil {
		return web.Fail(err)
	}

	team, err := model.FromRoute[models.Team](r)
	if err != nil {
		return web.Fail(err)
	}

	var form struct {
		UserID int64             `json:"user_id"`
		Role   models.MemberRole `json:"role"`
	}
	if err := r.ValidateInto(&form,
		rule.Field(&form.UserID, rule.Required, model.Exists[models.User]().WhereGroup(models.Staff)),
		rule.Field(&form.Role, rule.Required, rule.In(models.MemberLead, models.MemberAgent)),
	); err != nil {
		return web.Fail(err)
	}

	err = model.AttachWith(r, &team, map[int64]db.Values{form.UserID: {"role": form.Role}}, "members")
	if db.IsUniqueViolation(err) {
		return web.Invalid("user_id", "This user is in the team already.")
	}
	if err != nil {
		return web.Fail(err)
	}

	member, err := model.Related[models.TeamMember](&team, "members").Find(r, form.UserID)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(member)
}

// Destroy takes somebody out of a team.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Administer()); err != nil {
		return web.Fail(err)
	}

	team, err := model.FromRoute[models.Team](r)
	if err != nil {
		return web.Fail(err)
	}
	user, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}

	removed, err := model.DetachFrom(r, &team, "members", user)
	if err != nil {
		return web.Fail(err)
	}
	if removed == 0 {
		return web.Abortf(404, "User %d is not in this team.", user)
	}

	return web.NoContent()
}
