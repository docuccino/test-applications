package creditstatements

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Show makes the statement of a month, with the charges of that month. It is what the bank closes in the first days of the next.
func Show(r *web.Request) *web.Response {
	credit, err := model.FromRoute[models.Credit](r)
	if err != nil {
		return web.Fail(err)
	}
	month, err := monthOf(r)
	if err != nil {
		return web.Fail(err)
	}

	credit.Charges, err = model.Related[models.CreditCharge](&credit, "charges").
		Where("created_at", ">=", month).
		Where("created_at", "<", month.AddDate(0, 1, 0)).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"credit": credit, "month": month.Format("January 2006")})
}

func busy(status int, message string) error {
	return &web.Error{
		Status:  status,
		Message: message,
		Header:  http.Header{"Retry-After": {"60"}},
	}
}
