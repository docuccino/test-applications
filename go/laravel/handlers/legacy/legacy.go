package legacy

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/billing"
	"app/models"
)

func Balance(r *web.Request) *web.Response {
	credit, err := model.FromRoute[models.Credit](r)
	if err != nil {
		return web.Fail(err)
	}
	if credit.Expired(r) {
		return web.Fail(billing.ErrExpired)
	}

	return web.JSON(map[string]any{"ok": true, "balance": credit.Balance})
}
