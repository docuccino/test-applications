// Package devicephotos serves photographs of the devices, and the plans of the building.
package devicephotos

import (
	"net/http"
	"path"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	device, err := model.FromRoute[models.Device](r)
	if err != nil {
		return web.Fail(err)
	}
	if device.PhotoPath == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(storage.Use("local"), *device.PhotoPath).
		WithHeader("Cache-Control", "private, max-age=3600")
}

func Download(r *web.Request) *web.Response {
	device, err := model.FromRoute[models.Device](r)
	if err != nil {
		return web.Fail(err)
	}
	if device.PhotoPath == nil {
		return web.Abortf(http.StatusNotFound, "%s has not been photographed.", device.Name)
	}

	return web.DiskDownload(storage.Use("local"), *device.PhotoPath, device.SerialNumber+path.Ext(*device.PhotoPath))
}

type upload struct {
	Photo    *web.Upload   `json:"photo"`
	Details  []*web.Upload `json:"details"`
	Notes    *web.Upload   `json:"notes"`
	Caption  string        `json:"caption"`
	Replaces bool          `json:"replaces"`
}

// Store keeps a new photograph of a device, with close-ups and notes.
func Store(r *web.Request) *web.Response {
	device, err := model.FromRoute[models.Device](r)
	if err != nil {
		return web.Fail(err)
	}

	var in upload
	if err := r.ValidateInto(&in,
		rule.Field(&in.Photo, rule.Required, rule.Image, rule.Max(2048)),
		rule.Field(&in.Details, rule.Max(3), rule.Each(rule.File, rule.Extensions("jpg", "png"))),
		rule.Field(&in.Notes, rule.File, rule.Extensions("txt", "md"), rule.Max(16)),
		rule.Field(&in.Caption, rule.Max(140)),
	); err != nil {
		return web.Fail(err)
	}
	if device.PhotoPath != nil && !in.Replaces {
		return web.Invalid("replaces", "This device already has a photograph.")
	}

	stored, err := in.Photo.StoreAs(r, storage.Use("local"), "devices", device.SerialNumber+"."+in.Photo.Extension())
	if err != nil {
		return web.Fail(err)
	}
	device.PhotoPath = &stored
	if err := model.Save(r, &device); err != nil {
		return web.Fail(err)
	}

	details := make([]string, 0, len(in.Details))
	for _, file := range in.Details {
		details = append(details, file.Name)
	}

	return web.Created(map[string]any{
		"path":    stored,
		"bytes":   in.Photo.Size,
		"type":    in.Photo.ContentType(),
		"details": details,
		"notes":   in.Notes != nil,
		"caption": in.Caption,
	})
}

// Plan sends the floor plan that ships with the application.
func Plan(r *web.Request) *web.Response {
	file := "resources/floors/" + r.PathValue("floor") + ".svg"
	if r.Prefers("image/svg+xml", "application/octet-stream") == "application/octet-stream" {
		return web.Download(file, "floor-"+r.PathValue("floor")+".svg")
	}

	return web.File(file)
}
