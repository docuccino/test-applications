package makersearch

import (
	"go.laravel.com/search"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	in := struct {
		Terms string `json:"q"`
		From  string `json:"country"`
	}{}
	if err := r.QueryInto(&in, rule.Field(&in.Terms, rule.Required, rule.Min(2))); err != nil {
		return web.Fail(err)
	}

	makers, err := search.Query[models.Maker](in.Terms).
		WhereEqIf(in.From != "", "country", in.From).
		OrderBy("id").
		Paginate(r, r.Page(2))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(makers)
}
