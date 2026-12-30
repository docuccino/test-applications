package search

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
)

type Query struct {
	Q     string   `json:"q"`
	Types []string `json:"types"`
	Limit int      `json:"limit"`
}

func (f *Query) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Q, rule.Required, rule.Min(2), rule.Max(100)),
		rule.Field(&f.Types, rule.Each(rule.In("ticket", "article", "customer"))),
		rule.Field(&f.Limit, rule.Between(1, 25)),
	)
}

// A Hit is one thing that was found, whatever kind it is.
type Hit struct {
	Type  string `json:"type"`
	ID    any    `json:"id"`
	Title string `json:"title"`
}

// Show searches at once in everything that the token may read. Articles are
// for everybody, so only the published ones are found.
func Show(r *web.Request) *web.Response {
	query := Query{Types: []string{"article"}, Limit: 10}
	may := map[string]bool{"article": true, "ticket": accounts.CanRead(r, "tickets"), "customer": accounts.CanRead(r, "customers")}
	for _, kind := range []string{"ticket", "customer"} {
		if may[kind] {
			query.Types = append(query.Types, kind)
		}
	}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}

	hits := map[string][]Hit{}
	for _, kind := range query.Types {
		if !may[kind] {
			return web.Abortf(http.StatusForbidden, "This token may not search for a %s.", kind)
		}
		found, err := finders[kind](r, query)
		if err != nil {
			return web.Fail(err)
		}
		hits[kind] = found
	}

	return web.JSON(hits)
}

var finders = map[string]func(*web.Request, Query) ([]Hit, error){
	"ticket": func(r *web.Request, query Query) ([]Hit, error) {
		tickets, err := model.Query[models.Ticket]().Scope(models.CurrentTickets).WhereContains("subject", query.Q).Limit(query.Limit).Get(r)

		return hitsOf(tickets, "ticket", func(t models.Ticket) (any, string) { return t.ID, t.Subject }), err
	},
	"article": func(r *web.Request, query Query) ([]Hit, error) {
		articles, err := model.Query[models.Article]().WhereEq("status", models.ArticlePublished).WhereContains("title", query.Q).Limit(query.Limit).Get(r)

		return hitsOf(articles, "article", func(a models.Article) (any, string) { return a.Slug, a.Title }), err
	},
	"customer": func(r *web.Request, query Query) ([]Hit, error) {
		customers, err := model.Query[models.Customer]().Scope(models.CurrentCustomers).WhereContains("name", query.Q).Limit(query.Limit).Get(r)

		return hitsOf(customers, "customer", func(c models.Customer) (any, string) { return c.ID, c.Name }), err
	},
}

func hitsOf[T any](items []T, kind string, describe func(T) (any, string)) []Hit {
	hits := make([]Hit, 0, len(items))
	for _, item := range items {
		id, title := describe(item)
		hits = append(hits, Hit{Type: kind, ID: id, Title: title})
	}

	return hits
}
