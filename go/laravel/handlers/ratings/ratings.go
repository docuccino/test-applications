package ratings

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreRating struct {
	Score  int     `json:"score"`
	Remark *string `json:"remark"`
}

func (f *StoreRating) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Score, rule.Required, rule.Between(1, 5)),
		rule.Field(&f.Remark, rule.When(f.Score <= 2, rule.Required), rule.Max(1000)),
	)
}

func Show(r *web.Request) *web.Response {
	ticket, err := models.Tickets().With("rating").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if ticket.Rating == nil {
		return web.Abortf(http.StatusNotFound, "Nobody has rated this ticket yet.")
	}

	return web.JSON(ticket.Rating)
}

// Store rates how a ticket was handled. A customer does this once.
func Store(r *web.Request) *web.Response {
	ticket, err := models.Tickets().FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if !ticket.IsFinished() {
		return web.Fail(errNotFinished)
	}

	form, err := r.Validate[StoreRating]()
	if err != nil {
		return web.Fail(err)
	}

	rating := models.Rating{Score: form.Score, Remark: form.Remark}
	err = db.Transaction(r, func(ctx context.Context) error {
		// Somebody could open the ticket again while the rating is on its way.
		now, err := models.Tickets().LockForUpdate().Find(ctx, ticket.ID)
		if err != nil {
			return err
		}
		if !now.IsFinished() {
			return errNotFinished
		}

		return model.CreateRelated(ctx, &ticket, &rating)
	})
	if db.IsUniqueViolation(err) {
		return web.Abortf(http.StatusConflict, "This ticket has been rated already.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(rating)
}

var errNotFinished = &web.Error{
	Status:  http.StatusConflict,
	Message: "Rate a ticket once it is resolved.",
	Err:     errors.New("the ticket is not finished"),
}
