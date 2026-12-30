package publications

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Store publishes an article.
func Store(r *web.Request) *web.Response {
	article, denied := editable(r)
	if denied != nil {
		return denied
	}

	switch article.Status {
	case models.ArticlePublished:
		return web.Abortf(http.StatusConflict, "%q is already published.", article.Title)
	case models.ArticleArchived:
		return web.Abort(http.StatusGone)
	}

	if err := model.Update(r, &article, db.Values{
		"status":       models.ArticlePublished,
		"published_at": date.Now(r),
	}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(article)
}

// Destroy takes an article off the site again.
func Destroy(r *web.Request) *web.Response {
	article, denied := editable(r)
	if denied != nil {
		return denied
	}

	if err := model.Update(r, &article, db.Values{"status": models.ArticleDraft, "published_at": nil}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func editable(r *web.Request) (models.Article, *web.Response) {
	article, err := model.FromRoute[models.Article](r)
	if err != nil {
		return article, web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateArticle(&article)); err != nil {
		return article, web.Fail(err)
	}

	return article, nil
}
