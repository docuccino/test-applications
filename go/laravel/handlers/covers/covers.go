package covers

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreCover struct {
	Image *web.Upload `json:"image"`
	Alt   string      `json:"alt"`
}

func (StoreCover) Authorize(r *web.Request) error {
	article, err := model.FromRoute[models.Article](r)
	if err != nil {
		return err
	}

	return auth.Authorize(r, models.UpdateArticle(&article))
}

func (f *StoreCover) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Image, rule.Bail, rule.Required, rule.Image, rule.Max(4096)),
		rule.Field(&f.Alt, rule.Required, rule.Max(200)).Label("description"),
	)
}

// Store gives an article the picture at its top.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreCover]()
	if err != nil {
		return web.Fail(err)
	}

	article, err := model.FromRoute[models.Article](r)
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.Image.Store(r, storage.Use("public"), "covers")
	if err != nil {
		return web.Fail(err)
	}

	cover := models.Attachment{
		Name:        form.Alt,
		Path:        path,
		ContentType: form.Image.ContentType(),
		Size:        form.Image.Size,
	}
	if err := model.CreateRelated(r, &article, &cover); err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &cover, "attachable"); err != nil {
		return web.Fail(err)
	}

	return web.Created(cover)
}
