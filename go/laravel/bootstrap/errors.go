package bootstrap

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/billing"
	"app/problems"
	"app/training"
)

// errorsOf decides how the application answers when something goes wrong. Most
// of the API leaves that to Laravel. Billing answers problem details, the
// customers' API has a few answers of its own, and the old terminals get what
// they can read.
var errorsOf = web.Errors{
	Ignore:    func(err error) bool { return errors.Is(err, billing.ErrNetworkDown) },
	Render:    renderError,
	Respond:   problems.Finish,
	DontFlash: []string{"token", "code"},
}

func renderError(r *web.Request, err error) *web.Response {
	switch {
	case problems.Covers(r):
		return problems.Render(r, err)
	case r.Is("api/v1/*", "api/v2/*"):
		return renderPortal(r, err)
	}

	return nil
}

// renderPortal answers the errors that mean something to a customer.
func renderPortal(r *web.Request, err error) *web.Response {
	if soldOut, ok := errors.AsType[*training.SoldOutError](err); ok {
		return web.JSON(map[string]any{
			"error":     "sold_out",
			"message":   lang.Choice(r, soldOut.Remaining, "Only :count place is left.", "Only :count places are left."),
			"slot_id":   soldOut.Slot.ID,
			"remaining": soldOut.Remaining,
		}).WithStatus(http.StatusConflict)
	}
	if errors.Is(err, training.ErrClosed) {
		return web.JSON(map[string]string{
			"error":   "course_closed",
			"message": lang.Get(r, "This course is closed."),
		}).WithStatus(http.StatusGone)
	}
	if missing, ok := errors.AsType[*db.NotFoundError](err); ok {
		return web.JSON(map[string]string{
			"error":    "not_found",
			"message":  lang.Get(r, "We could not find that."),
			"resource": missing.Table,
		}).WithStatus(http.StatusNotFound)
	}

	switch status := web.StatusOf(err); status {
	case http.StatusLocked, http.StatusServiceUnavailable:
		return web.JSON(map[string]any{
			"error":   "try_again",
			"message": web.PublicMessage(r, err),
			"retry":   true,
		}).WithStatus(status)
	}

	return nil
}
