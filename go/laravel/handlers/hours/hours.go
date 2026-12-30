package hours

import (
	"encoding/json"
	"fmt"
	"time"

	"go.laravel.com/web"
)

// A Clock is a time of day.
type Clock time.Duration

func (c Clock) MarshalText() ([]byte, error) {
	d := time.Duration(c)
	return fmt.Appendf(nil, "%02d:%02d", int(d.Hours()), int(d.Minutes())%60), nil
}

type Opening struct {
	From Clock `json:"from"`
	To   Clock `json:"to"`
}

// Hours answers "closed" for a day the helpdesk does not open.
type Hours struct{ *Opening }

func (h Hours) MarshalJSON() ([]byte, error) {
	if h.Opening == nil {
		return json.Marshal("closed")
	}

	return json.Marshal(h.Opening)
}

var week = map[string]Hours{
	"monday":  {},
	"tuesday": {&Opening{Clock(10 * time.Hour), Clock(17 * time.Hour)}},
	"friday":  {&Opening{Clock(10 * time.Hour), Clock(21*time.Hour + 30*time.Minute)}},
}

func Index(*web.Request) *web.Response {
	return web.JSON(struct {
		Week     map[string]Hours `json:"week"`
		Timezone string           `json:"timezone"`
		Fee      any              `json:"fee"`
		Internal string           `json:"-"`
		LastCall int              `json:"last_call_minutes"`
	}{Week: week, Timezone: "Europe/Amsterdam", LastCall: 30})
}
