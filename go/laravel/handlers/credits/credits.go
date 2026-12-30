package credits

import (
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	credit, err := model.FromRoute[models.Credit](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(credit)
}

type issue struct {
	Holder    string    `json:"holder"`
	Balance   int64     `json:"balance"`
	ExpiresOn date.Date `json:"expires_on"`
}

func (f *issue) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Holder, rule.Required, rule.Max(60)),
		rule.Field(&f.Balance, rule.Between(0, 50_000)),
		rule.Field(&f.ExpiresOn, rule.Required, rule.TodayOrAfter, rule.BeforeOrEqual(date.Date{Year: 2036, Month: time.December, Day: 31})),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[issue]()
	if err != nil {
		return web.Fail(err)
	}

	credit := models.Credit{Holder: form.Holder, Balance: form.Balance, ExpiresOn: form.ExpiresOn}
	if err := model.Create(r, &credit); err != nil {
		return web.Fail(err)
	}

	return web.JSON(credit).WithStatus(http.StatusCreated)
}

func Destroy(r *web.Request) *web.Response {
	credit, err := model.FromRoute[models.Credit](r)
	if err != nil {
		return web.Fail(err)
	}
	if credit.Balance > 0 {
		return web.Abortf(http.StatusConflict, "There is still money on the credit.")
	}
	if err := model.Delete(r, &credit); err != nil {
		return web.Fail(err)
	}

	return nil
}
