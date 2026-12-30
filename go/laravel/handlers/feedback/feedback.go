// Package feedback takes the form that customers fill in after a course.
package feedback

import (
	"log/slog"

	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Form struct {
	Name    string            `json:"name"`
	Score   int               `json:"score"`
	Liked   []string          `json:"liked"`
	Course  Attended          `json:"course"`
	Answers map[string]string `json:"answers"`
	Consent bool              `json:"consent"`
}

type Attended struct {
	On    string `json:"on"`
	Seats *int   `json:"seats"`
}

func (a *Attended) Rules() validation.Rules {
	return validation.For(a, rule.Field(&a.On, rule.Required, rule.Date).Label("date of the course"))
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(80)),
		rule.Field(&f.Score, rule.Required, rule.Between(1, 10)).Label("score"),
		rule.Field(&f.Answers, rule.Each(rule.Max(200))),
		rule.Field(&f.Consent, rule.Accepted),
	)
}

// Store thanks customers in their own language.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "feedback", "score", form.Score)

	seats := 1
	if form.Course.Seats != nil {
		seats = *form.Course.Seats
	}

	return web.Created(map[string]any{
		"message": lang.Choice(r, seats, "Thank you for coming.", "Thank you all :count for coming."),
		"liked":   form.Liked,
		"answers": form.Answers,
	})
}
