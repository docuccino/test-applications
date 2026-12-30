// Package workflows holds work that takes days and waits for people.
package workflows

import (
	"uuid"

	"go.laravel.com/workflow"
)

// A Parcel is what the courier says about the box.
type Parcel struct {
	Barcode string  `json:"barcode"`
	Grams   int     `json:"grams"`
	Note    *string `json:"note"`
}

// A Pickup waits until the customer confirms the day, and then until the
// courier has the box.
type Pickup struct {
	DeviceID uuid.UUID `json:"device_id"`
	Key      string    `json:"key"`
}

func (p Pickup) Confirmed() workflow.Token[bool] {
	return workflow.Token[bool]("pickups." + p.Key + ".confirmed")
}

func (p Pickup) Collected() workflow.Token[Parcel] {
	return workflow.Token[Parcel]("pickups." + p.Key + ".collected")
}

func (p Pickup) Handle(run *workflow.Run) error {
	if _, err := run.WaitFor(p.Confirmed()); err != nil {
		return err
	}
	_, err := run.WaitFor(p.Collected())

	return err
}

var All = []any{Pickup{}}
