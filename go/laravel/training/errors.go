// Package training sells places on the courses.
package training

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/web"

	"app/models"
)

// ErrClosed means the course sells no more places.
var ErrClosed = errors.New("training: the course is closed")

// ErrPastSlot is a client error that needs no more than its status and text.
var ErrPastSlot error = &web.Error{
	Status:  http.StatusGone,
	Message: "This course has already started.",
	Header:  http.Header{"X-Reason": {"past-slot"}},
}

// A SoldOutError tells the application's error renderer how many places a
// slot has left.
type SoldOutError struct {
	Slot      models.Slot
	Remaining int
}

func (e *SoldOutError) Error() string {
	return fmt.Sprintf("training: slot %d has %d places left", e.Slot.ID, e.Remaining)
}

// A HeldError means another customer is paying for the last places. It answers
// for itself.
type HeldError struct {
	Until time.Time
}

func (e *HeldError) Error() string { return "training: the places are held until " + e.Until.String() }

func (e *HeldError) StatusCode() int { return http.StatusConflict }

func (e *HeldError) Respond(r *web.Request) *web.Response {
	if !r.ExpectsJSON() {
		return nil
	}

	return web.JSON(map[string]any{
		"error":      "slot_held",
		"held_until": e.Until.UTC(),
	}).WithStatus(e.StatusCode())
}

// A QuietPeriodError refuses group bookings before the training desk opens.
type QuietPeriodError struct {
	Opens time.Duration
}

func (e *QuietPeriodError) Error() string {
	return "Group bookings open again later today."
}

func (e *QuietPeriodError) StatusCode() int { return http.StatusServiceUnavailable }

func (e *QuietPeriodError) Header() http.Header {
	return http.Header{
		"Retry-After":     {strconv.Itoa(int(e.Opens.Seconds()))},
		"X-Training-Desk": {"closed"},
	}
}
