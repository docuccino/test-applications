// Package devices serves the devices that the helpdesk looks after.
package devices

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/files"
	"app/models"
	"app/responses"
)

// A Card is how the first version of the API shows a device.
type Card struct {
	Serial string  `json:"serial"`
	Name   string  `json:"name"`
	Maker  string  `json:"maker"`
	Size   string  `json:"size"`
	Value  float64 `json:"value,string"`
}

func card(device models.Device) Card {
	c := Card{
		Serial: device.SerialNumber,
		Name:   device.Name,
		Size:   size(device.Dimensions),
	}
	c.Value = device.ReplacementValue.Float64()
	if device.Maker != nil {
		c.Maker = device.Maker.Name
	}

	return c
}

// Cards lists devices by name, for clients of the first version.
func Cards(r *web.Request) *web.Response {
	in := struct {
		Kind    string `json:"kind"`
		PerPage int    `json:"per_page"`
	}{PerPage: 2}
	if err := r.QueryInto(&in); err != nil {
		return web.Fail(err)
	}

	devices, err := model.Query[models.Device]().
		With("maker").
		WhereEqIf(in.Kind != "", "kind", in.Kind).
		OrderBy("name").
		Paginate(r, r.PageNamed("p", min(max(in.PerPage, 1), 50)))
	if err != nil {
		return web.Fail(err)
	}

	page := devices.OnEachSide(1).Map(card)
	if in.Kind != "" {
		page = page.Appends(url.Values{"kind": {in.Kind}})
	}

	return web.JSON(page)
}

func ShowCard(r *web.Request) *web.Response {
	device, err := model.Query[models.Device]().With("maker").FromRouteBy(r, "serial", "serial_number")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(card(device))
}

type filters struct {
	Kind    []models.Kind `json:"kind"`
	Topic   string        `json:"topic"`
	Display *bool         `json:"in_service"`
	Order   string        `json:"order"`
	PerPage int           `json:"per_page"`
}

// Index lists the devices, a cursor at a time.
func Index(r *web.Request) *web.Response {
	in := filters{Order: "asc", PerPage: 2}
	if err := r.QueryInto(&in,
		rule.Field(&in.Kind, rule.Each(rule.In(models.Router, models.Printer, models.Phone, models.Monitor))),
		rule.Field(&in.PerPage, rule.Between(1, 100)),
	); err != nil {
		return web.Fail(err)
	}
	direction, err := db.ParseDirection(in.Order)
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Device]().With("maker", "topics")
	if len(in.Kind) > 0 {
		query = query.WhereIn("kind", in.Kind)
	}
	if in.Topic != "" {
		query = query.WhereRelationEq("topics", "name", in.Topic)
	}
	if in.Display != nil {
		query = query.WhereEq("in_service", *in.Display)
	}

	devices, err := query.
		OrderByDirection("serial_number", direction).
		CursorPaginate(r, r.Page(in.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(devices.WithQueryString())
}

func Show(r *web.Request) *web.Response {
	device, err := model.Query[models.Device]().
		With(accounts.Readable(r, "maker", "storeroom", "first_inspection", "current_loan", "topics")...).
		FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(device).WithHeader("Last-Modified", device.UpdatedAt.UTC().Format(http.TimeFormat))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreDevice]()
	if err != nil {
		return web.Fail(err)
	}

	device := form.device()
	if err := model.Create(r, &device); err != nil {
		return web.Fail(responses.Taken(r, err, "serial_number"))
	}

	res := web.Created(device)
	res.Header.Set("Location", r.Root()+"/api/v2/devices/"+device.ID.String())

	return res
}

func Update(r *web.Request) *web.Response {
	device, err := model.FromRoute[models.Device](r)
	if err != nil {
		return web.Fail(err)
	}
	if since := r.Header.Get("If-Unmodified-Since"); since != "" {
		if at, err := http.ParseTime(since); err == nil && device.UpdatedAt.After(at) {
			return web.Abortf(http.StatusPreconditionFailed, "%s", lang.Get(r, "The device changed after :moment.", "moment", since))
		}
	}

	form, err := r.Validate[UpdateDevice]()
	if err != nil {
		return web.Fail(err)
	}

	if title, ok := form.Name.Get(); ok {
		device.Name = title
	}
	if storeroom, ok := form.StoreroomID.Get(); ok {
		device.StoreroomID = storeroom
	}
	if form.PurchasedOn.Present {
		device.PurchasedOn = form.PurchasedOn.Value
	}
	if value, ok := form.ReplacementValue.Get(); ok {
		device.ReplacementValue = value
	}
	if err := model.Save(r, &device); err != nil {
		return web.Fail(err)
	}

	return web.JSON(device)
}

// Destroy removes a device with its photograph, unless somebody has it on loan.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, manageDevices); err != nil {
		return web.Fail(err)
	}
	device, err := model.FromRoute[models.Device](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := db.Transaction(r, func(ctx context.Context) error {
		// Nobody can borrow it from here on. See the handler of the loans.
		device, err := model.Query[models.Device]().LockForUpdate().Find(ctx, device.ID)
		if err != nil {
			return err
		}
		// A loan that is over does not count, and one that has yet to begin does.
		lent, err := model.Related[models.Loan](&device, "loans").WhereTodayOrAfter("due_on").Exists(ctx)
		if err != nil {
			return err
		}
		if lent {
			// Not to whom, because the token may not read loans.
			return web.Errorf(http.StatusConflict, "The device is on loan, or will be soon.")
		}
		if err := model.Delete(ctx, &device); err != nil {
			return err
		}

		return files.After(ctx, storage.Use("local"), device.PhotoPath)
	}); err != nil {
		return web.Fail(err)
	}

	return nil
}

type lookup struct {
	Page    int      `json:"page"`
	Cursor  string   `json:"cursor"`
	PerPage int      `json:"per_page"`
	Terms   []string `json:"terms"`
}

// Lookup finds devices by words in the name. The terms, and the cursor, come
// in the body because screens send long lists of them.
func Lookup(r *web.Request) *web.Response {
	in, err := r.Bind[lookup]()
	if err != nil {
		return web.Fail(err)
	}

	if len(in.Terms) > 20 {
		return web.Invalid("terms", "Send at most 20 terms.")
	}

	page := r.Page(min(max(in.PerPage, 1), 100))
	if in.Cursor != "" {
		if page.Cursor, err = paginationCursor(in.Cursor); err != nil {
			return web.Invalid("cursor", "The cursor is invalid.")
		}
	}

	devices, err := model.Query[models.Device]().
		When(len(in.Terms) > 0, func(q *model.Builder[models.Device]) *model.Builder[models.Device] {
			return q.WhereGroup(func(q *model.Builder[models.Device]) *model.Builder[models.Device] {
				for _, term := range in.Terms {
					q = q.OrWhereLike("name", "%"+strings.TrimSpace(term)+"%", false)
				}

				return q
			})
		}).
		OrderBy("serial_number").
		CursorPaginate(r, page)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(devices.Map(func(device models.Device) map[string]any {
		return map[string]any{"id": device.ID, "name": device.Name}
	}))
}
