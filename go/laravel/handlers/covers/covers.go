package covers

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/files"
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

// Show sends the cover to everybody who may read the article.
func Show(r *web.Request) *web.Response {
	article, err := model.Query[models.Article]().With("cover").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewArticle(&article)); err != nil {
		return web.Fail(err)
	}
	if article.Cover == nil {
		return web.Abortf(http.StatusNotFound, "This article has no cover.")
	}

	// Not for a cache that others share, because it depends on who asks.
	return web.DiskFile(storage.From(r), article.Cover.Path).
		WithHeader("Cache-Control", "private, max-age=3600")
}

// Store gives an article the picture at its top, instead of the one it had.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreCover]()
	if err != nil {
		return web.Fail(err)
	}

	article, err := model.FromRoute[models.Article](r)
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.Image.Store(r, storage.From(r), "covers")
	if err != nil {
		return web.Fail(err)
	}

	cover := models.Attachment{
		Name:        form.Alt,
		Path:        path,
		ContentType: form.Image.ContentType(),
		Size:        form.Image.Size,
	}
	if err := db.Transaction(r, func(ctx context.Context) error {
		// The lock makes a second cover wait, so that it finds and deletes this one.
		// An article that was deleted meanwhile gets none.
		if _, err := model.Query[models.Article]().LockForUpdate().Find(ctx, article.ID); err != nil {
			return err
		}
		old, err := model.Related[models.Attachment](&article, "cover").Get(ctx)
		if err != nil {
			return err
		}
		if err := files.Remove(ctx, old...); err != nil {
			return err
		}

		return model.CreateRelated(ctx, &article, &cover)
	}); err != nil {
		return web.Fail(files.Undo(r, err, storage.From(r), path))
	}
	if err := model.Load(r, &cover, "attachable"); err != nil {
		return web.Fail(err)
	}

	return web.Created(cover)
}
