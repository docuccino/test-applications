package uploads

import (
	"path"
	"time"
	"uuid"

	"go.laravel.com/storage"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// Store lets a client send a large file straight to the disk. Laravel holds the
// upload to its usual limit, and nothing serves the file before it is looked at.
func Store(r *web.Request) *web.Response {
	var in struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}
	if err := r.ValidateInto(&in,
		rule.Field(&in.Name, rule.Required, rule.EndsWith(".tif", ".mp4")),
		rule.Field(&in.Type, rule.Required, rule.In("image/tiff", "video/mp4")),
	); err != nil {
		return web.Fail(err)
	}

	upload, err := storage.TemporaryUploadURLWithType(r, path.Join("incoming", uuid.NewV7().String(), path.Base(in.Name)), 5*time.Minute, in.Type)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"url":     upload.URL,
		"method":  upload.Method,
		"headers": upload.Header,
	})
}
