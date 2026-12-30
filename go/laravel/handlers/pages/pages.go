// Package pages serves the few pages that links in answers and mails lead to.
package pages

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Article shows a published article on the public site.
func Article(r *web.Request) *web.Response {
	article, err := model.Query[models.Article]().
		WhereEq("status", models.ArticlePublished).
		With("category").
		FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("pages.article", article)
}

func Contact(*web.Request) *web.Response {
	return web.HTML("<!DOCTYPE html><title>Contact</title><p>Write to help@example.com.</p>")
}
