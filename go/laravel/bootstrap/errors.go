package bootstrap

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/web"

	querybuilder "github.com/spatie/laravel-query-builder-go"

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
	case r.Is("api/framework/*"):
		return nil
	case r.Is("api/v1/*", "api/v2/*"):
		if res := renderPortal(r, err); res != nil {
			return res
		}
	}

	return renderQuery(r, err)
}

// renderQuery answers what is wrong with a query in words of the API, not in
// those of the packages that found it.
func renderQuery(r *web.Request, err error) *web.Response {
	// Laravel answers a 400 here. The rules are those of a body, so a client can
	// treat the answer the same.
	if invalid, ok := errors.AsType[*web.InputError](err); ok && web.StatusOf(err) == http.StatusBadRequest {
		return web.JSON(map[string]any{
			"message": web.PublicMessage(r, invalid),
			"errors":  invalid.Fields,
		}).WithStatus(http.StatusUnprocessableEntity)
	}
	if unknown, ok := errors.AsType[*querybuilder.QueryError](err); ok {
		return web.JSON(map[string]any{
			"message": lang.Get(r, "These "+unknown.Kind+" are not offered: :names.", "names", strings.Join(unknown.Unknown, ", ")),
			"allowed": append([]string{}, unknown.Allowed...),
		}).WithStatus(http.StatusBadRequest)
	}
	if value, ok := errors.AsType[*querybuilder.ValueError](err); ok {
		return web.JSON(map[string]string{
			"message": lang.Get(r, "The filter :name does not take this value.", "name", value.Name),
		}).WithStatus(http.StatusBadRequest)
	}
	if _, ok := errors.AsType[*db.DirectionError](err); ok {
		return web.JSON(map[string]string{"message": "The direction is asc or desc."}).WithStatus(http.StatusBadRequest)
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

	if quiet, ok := errors.AsType[*training.QuietPeriodError](err); ok {
		return tryAgain(http.StatusServiceUnavailable, lang.Get(r, quiet.Error()))
	}

	switch status := web.StatusOf(err); status {
	case http.StatusLocked, http.StatusServiceUnavailable:
		message := web.PublicMessage(r, err)
		if _, busy := errors.AsType[*cache.LockTimeoutError](err); busy {
			message = lang.Get(r, "Somebody else is busy with this.")
		}

		return tryAgain(status, message)
	}

	return nil
}

func tryAgain(status int, message string) *web.Response {
	return web.JSON(map[string]any{
		"error":   "try_again",
		"message": message,
		"retry":   true,
	}).WithStatus(status)
}
