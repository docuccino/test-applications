package creditcharges

import (
	"errors"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	credit, err := model.FromRoute[models.Credit](r)
	if err != nil {
		return web.Fail(err)
	}

	var in struct {
		Amount    int64  `json:"amount"`
		Reference string `json:"reference"`
	}
	if err := r.ValidateInto(&in,
		rule.Field(&in.Amount, rule.Required, rule.Min(1)),
		rule.Field(&in.Reference, rule.Required, rule.Regex(`^[A-Z]+-[A-Z0-9]+$`)),
	); err != nil {
		return web.Fail(err)
	}

	charge, err := billing.ChargeCredit(r, &credit, in.Amount, in.Reference)
	switch {
	case errors.Is(err, billing.ErrNetworkDown):
		return web.Fail(&web.Error{
			Status:  http.StatusBadGateway,
			Message: "The issuer did not answer, and nothing was charged. Send the same reference again.",
			Err:     err,
		})
	case err != nil:
		return web.Fail(err)
	}

	return web.Created(charge)
}
