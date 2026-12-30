// Package coursetopics switches the topics of a course on and off.
package coursetopics

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Toggle answers with which topics came and which went.
func Toggle(r *web.Request) *web.Response {
	course, err := model.FromRoute[models.Course](r)
	if err != nil {
		return web.Fail(err)
	}

	in := struct {
		Topics []int64 `json:"topics"`
	}{}
	if err := r.ValidateInto(&in,
		rule.Field(&in.Topics, rule.Required, rule.Each(rule.Exists("topics", "id"))),
	); err != nil {
		return web.Fail(err)
	}

	changes, err := db.TransactionValue(r, func(ctx context.Context) (model.Changes[int64], error) {
		// The lock makes a second request wait, which would add the same topics otherwise.
		if _, err := model.Query[models.Course]().LockForUpdate().Find(ctx, course.ID); err != nil {
			return model.Changes[int64]{}, err
		}

		return model.Toggle(ctx, &course, "topics", in.Topics)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"course": course.Slug, "changes": changes})
}
