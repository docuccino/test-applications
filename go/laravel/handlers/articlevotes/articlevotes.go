package articlevotes

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type vote struct {
	Helpful bool `json:"helpful"`
}

// Store counts whether an article helped its reader.
func Store(r *web.Request) *web.Response {
	article, err := model.Query[models.Article]().WhereEq("status", models.ArticlePublished).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	input, err := r.Bind[vote]()
	if err != nil {
		return web.Fail(err)
	}

	column := "unhelpful_votes"
	if input.Helpful {
		column = "helpful_votes"
	}
	if err := model.Increment(r, &article, column, 1); err != nil {
		return web.Fail(err)
	}

	return web.JSON(struct {
		Helpful int `json:"helpful"`
		Other   int `json:"other"`
	}{article.HelpfulVotes, article.OtherVotes})
}
