package deviceexports

import (
	"encoding/csv"
	"fmt"
	"io"
	"iter"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
)

type line struct {
	Serial  string   `json:"serial"`
	Name    string   `json:"name"`
	Colours []string `json:"colours,omitempty"`
}

// Show streams every device, as an object of JSON or as CSV.
func Show(r *web.Request) *web.Response {
	devices := model.Query[models.Device]().OrderBy("serial_number").Cursor(r)

	if r.Prefers("application/json", "text/csv") == "text/csv" {
		return web.StreamDownload("devices.csv", func(w io.Writer) error { return writeCSV(w, devices) })
	}

	return web.JSONStream[line]{
		Key: "devices",
		Items: func(yield func(line, error) bool) {
			for device, err := range devices {
				if !yield(line{device.SerialNumber, device.Name, device.Colors}, err) {
					return
				}
			}
		},
	}.Response()
}

func writeCSV(w io.Writer, devices iter.Seq2[models.Device, error]) error {
	out := csv.NewWriter(w)
	if err := out.Write([]string{"serial", "name", "value"}); err != nil {
		return err
	}
	for device, err := range devices {
		if err != nil {
			return err
		}
		if err := out.Write([]string{responses.Cell(device.SerialNumber), responses.Cell(device.Name), fmt.Sprint(device.ReplacementValue)}); err != nil {
			return err
		}
	}
	out.Flush()

	return out.Error()
}
