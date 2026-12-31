package articles

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	querybuilder "github.com/spatie/laravel-query-builder-go"

	"app/files"
	"app/models"
	"app/queries"
)

// Article is what the author fills in, for a new article and for a change.
type Article struct {
	Title      string  `json:"title"`
	Slug       *string `json:"slug"`
	CategoryID int64   `json:"category_id"`
	Excerpt    *string `json:"excerpt"`
	Body       string  `json:"body"`
	TagIDs     []int64 `json:"tag_ids"`
}

func (f *Article) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Between(5, 120)),
		rule.Field(&f.Slug, rule.Max(120), rule.When(f.Title != "" && str.Slug(f.Title) == "", rule.Required), rule.Regex(`^[a-z0-9]+(-[a-z0-9]+)*$`)),
		rule.Field(&f.CategoryID, rule.Required, model.Exists[models.Category]()),
		rule.Field(&f.Excerpt, rule.Max(300)),
		rule.Field(&f.Body, rule.Required, rule.Min(20)),
		rule.Field(&f.TagIDs, rule.Max(8), rule.Each(rule.Distinct, model.Exists[models.Tag]())),
	)
}

func (f *Article) slug() string {
	if f.Slug != nil {
		return *f.Slug
	}

	return str.Slug(f.Title)
}

// Summary is an article in a list, without its body.
type Summary struct {
	Title       string        `json:"title"`
	Slug        string        `json:"slug"`
	Excerpt     *string       `json:"excerpt"`
	Category    *CategoryLink `json:"category"`
	HelpfulRate float64       `json:"helpful_rate"`
}

type CategoryLink struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func summarize(article models.Article) Summary {
	summary := Summary{Title: article.Title, Slug: article.Slug, Excerpt: article.Excerpt}
	if article.Category != nil {
		summary.Category = &CategoryLink{ID: article.Category.ID, Name: article.Category.Name}
	}
	if votes := article.HelpfulVotes + article.OtherVotes; votes > 0 {
		summary.HelpfulRate = float64(article.HelpfulVotes) / float64(votes)
	}

	return summary
}

var sorts = []querybuilder.Sort[models.Article]{
	querybuilder.FieldSort[models.Article]("title"),
	querybuilder.FieldSort[models.Article]("published", "published_at"),
	querybuilder.FieldSort[models.Article]("votes", "helpful_votes"),
}

// Index lists the published articles, newest first.
func Index(r *web.Request) *web.Response {
	input, err := queries.From(r, querybuilder.From(r))
	if err != nil {
		return web.Fail(err)
	}

	query, err := querybuilder.For(model.Query[models.Article]().WhereEq("status", models.ArticlePublished).With("category"), input).
		Config(querybuilder.From(r)).
		AllowedFilters(
			querybuilder.Partial[models.Article]("title"),
			querybuilder.Exact[models.Article]("category", "category_id"),
			querybuilder.CallbackFilter("tag", taggedWith),
			querybuilder.Operator[models.Article]("votes", ">=", "helpful_votes"),
		).
		AllowedSorts(sorts...).
		DefaultSorts(
			querybuilder.FieldSort[models.Article]("-published_at"),
			querybuilder.FieldSort[models.Article]("-id"),
		).
		Build(r)
	if err != nil {
		return web.Fail(err)
	}

	articles, err := query.SimplePaginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(articles.WithQueryString().Map(summarize))
}

func taggedWith(_ context.Context, q *model.Builder[models.Article], value any, _ string) (*model.Builder[models.Article], error) {
	return q.WhereRelationEq("tags", "name", value), nil
}

// A Page is an article as the whole world may read it.
type Page struct {
	models.Article
	Author *Author `json:"author"`
}

// An Author has a name, and nothing else of the account behind it.
type Author struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Show finds an article by its slug. Guests only see published ones.
func Show(r *web.Request) *web.Response {
	article, err := model.Query[models.Article]().With("category", "user", "tags", "cover").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewArticle(&article)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(Page{article, &Author{article.User.ID, article.User.Name}})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Article]()
	if err != nil {
		return web.Fail(err)
	}

	article := models.Article{
		CategoryID: form.CategoryID,
		UserID:     models.CurrentUser(r).ID,
		Title:      form.Title,
		Slug:       form.slug(),
		Excerpt:    form.Excerpt,
		Body:       form.Body,
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &article); err != nil {
			return err
		}

		return saveTags(ctx, &article, form.TagIDs)
	})
	if db.IsUniqueViolation(err) {
		return web.Invalid("slug", "Another article already has this slug.")
	}
	if err != nil {
		return web.Fail(err)
	}

	link, err := urls.Route(r, "articles.show", &article)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(article).WithHeader("Location", link)
}

func Update(r *web.Request) *web.Response {
	article, err := model.FromRoute[models.Article](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateArticle(&article)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Article]()
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		// The lock makes a second change wait, which would add the same tags otherwise.
		if _, err := model.Query[models.Article]().LockForUpdate().Find(ctx, article.ID); err != nil {
			return err
		}
		if err := model.Update(ctx, &article, db.Values{
			"category_id": form.CategoryID,
			"title":       form.Title,
			"slug":        form.slug(),
			"excerpt":     form.Excerpt,
			"body":        form.Body,
		}); err != nil {
			return err
		}

		return saveTags(ctx, &article, form.TagIDs)
	})
	if db.IsUniqueViolation(err) {
		return web.Invalid("slug", "Another article already has this slug.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(article)
}

func saveTags(ctx context.Context, article *models.Article, ids []int64) error {
	if _, err := model.Sync(ctx, article, "tags", ids); err != nil {
		return err
	}

	return model.Load(ctx, article, "tags")
}

// Destroy deletes an article with its cover, and takes its tags off.
func Destroy(r *web.Request) *web.Response {
	article, err := model.FromRoute[models.Article](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.DeleteArticle(&article)); err != nil {
		return web.Fail(err)
	}

	if err := db.Transaction(r, func(ctx context.Context) error {
		// The article gets no other cover from here on. See the handler of the covers.
		if _, err := model.Query[models.Article]().LockForUpdate().Find(ctx, article.ID); err != nil {
			return err
		}
		covers, err := model.Related[models.Attachment](&article, "cover").Get(ctx)
		if err != nil {
			return err
		}
		if err := files.Remove(ctx, covers...); err != nil {
			return err
		}
		if _, err := model.Sync(ctx, &article, "tags", []int64{}); err != nil {
			return err
		}

		return model.Delete(ctx, &article)
	}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
