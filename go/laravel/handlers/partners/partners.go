// Package partners shows a partner what we look after for it, and nothing else.
package partners

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Hello greets the partner.
func Hello(r *web.Request) *web.Response {
	return web.Text("Hello " + r.PathValue("partner"))
}

func Device(r *web.Request) *web.Response {
	device, err := model.Query[models.Device]().
		WhereEq("partner", r.PathValue("partner")).
		With("maker").
		FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(device)
}

func Credit(r *web.Request) *web.Response {
	credit, err := model.Query[models.Credit]().WhereEq("partner", r.PathValue("partner")).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(credit)
}

// CloseCredit answers with nothing, which the partner's envelope turns into a success.
func CloseCredit(r *web.Request) *web.Response {
	credit, err := model.Query[models.Credit]().WhereEq("partner", r.PathValue("partner")).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if credit.Balance > 0 {
		return web.Abortf(http.StatusConflict, "There is still money on the credit.")
	}
	if err := model.Delete(r, &credit); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
