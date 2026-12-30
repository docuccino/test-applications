package tags

import (
	"context"
	"net/http"

	querybuilder "github.com/spatie/laravel-query-builder-go"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/responses"
)

type StoreTag struct {
	Name  string       `json:"name" transform:"lowercase"`
	Color models.Color `json:"color"`
}

func (f *StoreTag) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(30), rule.AlphaDash, rule.NotIn("all", "none"), model.Unique[models.Tag]()),
		rule.Field(&f.Color, rule.Required),
	)
}

// A Row is a tag with only the fields that were asked for.
type Row struct {
	ID    int64         `json:"id,omitzero"`
	Name  string        `json:"name,omitzero"`
	Color *models.Color `json:"color,omitzero"`
}

// Index lists the tags. With `fields[tags]`, each one has only those fields.
func Index(r *web.Request) *web.Response {
	input, err := querybuilder.FromRequest(r.Request)
	if err != nil {
		return web.Fail(err)
	}

	query := querybuilder.For(model.Query[models.Tag](), input).
		Config(querybuilder.From(r)).
		AllowedFields("tags", "id", "name", "color").
		AllowedFilters(querybuilder.BeginsWith[models.Tag]("name")).
		AllowedSorts(querybuilder.FieldSort[models.Tag]("name")).
		DefaultSorts(querybuilder.FieldSort[models.Tag]("name"))

	fields := input.Fields(querybuilder.From(r))
	for table := range fields {
		if table != "tags" {
			return web.Abortf(http.StatusBadRequest, "Only the fields of tags can be chosen.")
		}
	}
	if len(fields) == 0 {
		tags, err := query.Get(r)
		if err != nil {
			return web.Fail(err)
		}

		return web.JSON(tags)
	}

	selected, err := query.Select(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := selected.Get[Row](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(rows)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTag]()
	if err != nil {
		return web.Fail(err)
	}

	tag := models.Tag{Name: form.Name, Color: form.Color}
	if err := model.Create(r, &tag); err != nil {
		return web.Fail(responses.Taken(r, err, "name"))
	}

	return web.Created(tag)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Administer()); err != nil {
		return web.Fail(err)
	}

	tag, err := model.FromRoute[models.Tag](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &tag); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Replace gives a ticket exactly the tags that were sent.
func Replace(r *web.Request) *web.Response {
	ticket, err := models.Tickets().FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateTicket(&ticket)); err != nil {
		return web.Fail(err)
	}

	var form struct {
		IDs []int64 `json:"tag_ids"`
	}
	if err := r.ValidateInto(&form,
		rule.Field(&form.IDs, rule.Present, rule.Max(10), rule.Each(rule.Distinct, model.Exists[models.Tag]())),
	); err != nil {
		return web.Fail(err)
	}

	changes, err := db.TransactionValue(r, func(ctx context.Context) (model.Changes[int64], error) {
		// The lock makes a second request wait, which would add the same tags otherwise.
		if _, err := models.Tickets().LockForUpdate().Find(ctx, ticket.ID); err != nil {
			return model.Changes[int64]{}, err
		}

		return model.Sync(ctx, &ticket, "tags", form.IDs)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string][]int64{"attached": changes.Attached, "detached": changes.Detached})
}
