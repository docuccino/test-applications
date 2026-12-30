// Package pages serves the few pages that links in answers and mails lead to.
package pages

import (
	"log/slog"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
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

// Account shows people their own account. A guest signs in first, and then
// comes back here.
func Account(r *web.Request) *web.Response {
	return web.View("pages.account", models.CurrentUser(r))
}

type message struct {
	Email   string `json:"email" transform:"lowercase"`
	Message string `json:"message"`
}

func (f *message) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Message, rule.Required, rule.Max(2000)),
	)
}

// Contact takes the form of the contact page. A browser goes back to the page,
// with the errors and what was typed, or with our thanks.
func Contact(r *web.Request) *web.Response {
	form, err := r.Validate[message]()
	if err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "message from the contact page", "length", len(form.Message))

	return web.RedirectRoute("contact").WithStatus(http.StatusSeeOther).With("status", "Thank you. We will answer soon.")
}
