// Package coursedevices decides which devices a course uses.
package coursedevices

import (
	"context"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type kit struct {
	Devices map[string]spot `json:"devices"`
}

type spot struct {
	Position     int     `json:"position"`
	Instructions *string `json:"instructions"`
}

func (s *spot) Rules() validation.Rules {
	return validation.For(s,
		rule.Field(&s.Position, rule.Required, rule.Min(1)),
		rule.Field(&s.Instructions, rule.Max(400)),
	)
}

// Update replaces the devices of a course, and tells which changed.
func Update(r *web.Request) *web.Response {
	course, err := model.FromRoute[models.Course](r)
	if err != nil {
		return web.Fail(err)
	}

	var in kit
	if err := r.ValidateInto(&in, rule.Field(&in.Devices, rule.Present, rule.Max(40))); err != nil {
		return web.Fail(err)
	}

	links := make(map[uuid.UUID]db.Values, len(in.Devices))
	for key, spot := range in.Devices {
		id, err := uuid.Parse(key)
		if err != nil {
			return web.Invalid("devices", "The devices must be listed by their keys.")
		}
		links[id] = db.Values{"position": spot.Position, "instructions": spot.Instructions}
	}
	changes, err := db.TransactionValue(r, func(ctx context.Context) (model.Changes[uuid.UUID], error) {
		// The lock makes a second request wait, which would add the same devices otherwise.
		if _, err := model.Query[models.Course]().LockForUpdate().Find(ctx, course.ID); err != nil {
			return model.Changes[uuid.UUID]{}, err
		}

		return model.SyncWith(ctx, &course, "devices", links)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(changes)
}
