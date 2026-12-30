package comments

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/files"
	"app/models"
	"app/policies"
)

type StoreComment struct {
	Body     string `json:"body"`
	Internal bool   `json:"internal"`
}

func (f *StoreComment) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(5000)))
}

type UpdateComment struct {
	Body     validation.Sometimes[string] `json:"body"`
	Internal validation.Sometimes[bool]   `json:"internal"`
}

func (UpdateComment) Authorize(r *web.Request) error {
	comment, err := models.Comments().FromRoute(r)
	if err != nil {
		return err
	}

	return auth.Authorize(r, policies.UpdateComment(&comment))
}

func (f *UpdateComment) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(5000)))
}

// Index pages through the conversation on a ticket.
func Index(r *web.Request) *web.Response {
	ticket, err := models.Tickets().FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	comments, err := model.Related[models.Comment](&ticket).
		With("user").
		OrderBy("id").
		SimplePaginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(comments)
}

func Show(r *web.Request) *web.Response {
	ticket, err := models.Tickets().FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	comment, err := model.Related[models.Comment](&ticket).With("user", "attachments").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(comment)
}

func Store(r *web.Request) *web.Response {
	ticket, err := models.Tickets().FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreComment]()
	if err != nil {
		return web.Fail(err)
	}

	comment := models.Comment{Body: form.Body, Internal: form.Internal}
	model.Associate(&comment, models.CurrentUser(r))
	if err := model.CreateRelated(r, &ticket, &comment); err != nil {
		return web.Fail(err)
	}

	return web.Created(comment)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateComment]()
	if err != nil {
		return web.Fail(err)
	}

	comment, err := models.Comments().FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &comment, db.Values{"body": form.Body, "internal": form.Internal}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(comment)
}

// Destroy deletes a comment with its files.
func Destroy(r *web.Request) *web.Response {
	comment, err := models.Comments().FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateComment(&comment)); err != nil {
		return web.Fail(err)
	}

	if err := db.Transaction(r, func(ctx context.Context) error {
		attached, err := model.Related[models.Attachment](&comment, "attachments").Get(ctx)
		if err != nil {
			return err
		}
		if err := files.Remove(ctx, attached...); err != nil {
			return err
		}

		return model.Delete(ctx, &comment)
	}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
