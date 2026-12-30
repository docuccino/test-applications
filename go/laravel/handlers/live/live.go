// Package live pushes what happens in the building to screens and apps.
package live

import (
	"errors"
	"iter"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type occupancy struct {
	SlotID int64 `json:"slot_id"`
	Taken  int   `json:"taken"`
	Free   int   `json:"free"`
}

// Slots sends how full each slot is, from the event the client saw last.
func Slots(r *web.Request) *web.Response {
	last, _ := strconv.ParseInt(r.Header.Get("Last-Event-ID"), 10, 64)
	slots, err := models.Slots().
		WithSum("bookings", "seats").
		Where("id", ">", last).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.EventStream{
		Events:    occupancies(slots),
		KeepAlive: 30 * time.Second,
		End:       &web.Event{Name: "done", Data: map[string]int{"sent": len(slots)}},
	}.Response()
}

func occupancies(slots []models.Slot) iter.Seq[web.Event] {
	return func(yield func(web.Event) bool) {
		for _, slot := range slots {
			taken := 0
			if slot.Taken != nil {
				taken = *slot.Taken
			}
			if !yield(web.Event{
				Name: "occupancy",
				ID:   strconv.FormatInt(slot.ID, 10),
				Data: occupancy{slot.ID, taken, slot.Capacity - taken},
			}) {
				return
			}
		}
	}
}

// Announcements uses the default end of a stream.
func Announcements(r *web.Request) *web.Response {
	now := date.Now(r)

	return web.Events(func(yield func(web.Event) bool) {
		_ = yield(web.Event{Data: lang.Get(r, "The phones close at 17:00.")}) &&
			yield(web.Event{OmitName: true, Data: map[string]any{"at": now.UTC(), "line": 2}})
	})
}

var errSensor = errors.New("live: the sensor hung up")

// Climate breaks off when a sensor does.
func Climate(r *web.Request) *web.Response {
	storeroom, err := model.FromRoute[models.Storeroom](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.EventStream{
		Stream: func(send func(web.Event) error) error {
			if err := send(web.Event{Name: "climate", Data: storeroom.Climate}); err != nil {
				return err
			}
			if storeroom.SensorAddress == nil {
				return errSensor
			}

			return nil
		},
		WithoutEndEvent: true,
	}.Response()
}
