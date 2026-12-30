package categories

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/responses"
)

type StoreCategory struct {
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
	Position int    `json:"position"`
}

func (StoreCategory) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.Administer())
}

func (f *StoreCategory) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80), model.Unique[models.Category]()),
		rule.Field(&f.ParentID, model.Exists[models.Category]().Where("parent_id", nil)),
		rule.Field(&f.Position, rule.Min(0), rule.Max(999)),
	)
}

// Index lists the top categories, each with the ones below it.
func Index(r *web.Request) *web.Response {
	categories, err := model.Query[models.Category]().
		WhereNull("parent_id").
		With("children").
		WithCount("published_articles").
		OrderBy("position").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(categories)
}

// Articles pages through what was published in one category.
func Articles(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r)
	if err != nil {
		return web.Fail(err)
	}

	articles, err := model.Related[models.Article](&category, "published_articles").
		Latest("published_at").
		Latest("id").
		CursorPaginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(articles)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreCategory]()
	if err != nil {
		return web.Fail(err)
	}

	category := models.Category{Name: form.Name, ParentID: form.ParentID, Position: form.Position}
	if err := model.Create(r, &category); err != nil {
		return web.Fail(responses.Taken(r, err, "name"))
	}

	return web.Created(category)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Administer()); err != nil {
		return web.Fail(err)
	}

	category, err := model.FromRoute[models.Category](r)
	if err != nil {
		return web.Fail(err)
	}

	var form struct {
		Name     string `json:"name"`
		Position *int   `json:"position"`
	}
	if err := r.ValidateInto(&form,
		rule.Field(&form.Name, rule.Required, rule.Max(80), model.Unique[models.Category]().Ignore(category)),
		rule.Field(&form.Position, rule.Between(0, 999)),
	); err != nil {
		return web.Fail(err)
	}

	values := db.Values{"name": form.Name}
	if form.Position != nil {
		values["position"] = *form.Position
	}
	if err := model.Update(r, &category, values); err != nil {
		return web.Fail(responses.Taken(r, err, "name"))
	}

	return web.JSON(category)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Administer()); err != nil {
		return web.Fail(err)
	}

	category, err := model.Query[models.Category]().WithCount("articles", "children").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if *category.ArticlesCount > 0 {
		return web.Abortf(http.StatusConflict, "Move the %d articles in %s first.", *category.ArticlesCount, category.Name)
	}

	if *category.ChildrenCount > 0 {
		return web.Abortf(http.StatusConflict, "Delete the categories below %s first.", category.Name)
	}

	if err := model.Delete(r, &category); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
