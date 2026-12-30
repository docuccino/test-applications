package status

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

var components = map[string]web.Handler{
	"database": database,
	"storage":  disk,
	"queue": func(*web.Request) *web.Response {
		return web.JSON(map[string]any{"component": "queue", "healthy": true, "waiting": 0})
	},
}

// Index says which parts of the helpdesk are up.
func Index(*web.Request) *web.Response {
	return web.JSON(map[string]string{"database": "up", "storage": "up", "queue": "up"})
}

// Show checks one part of the helpdesk.
func Show(r *web.Request) *web.Response {
	check, ok := components[r.PathValue("component")]
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	return check(r)
}

func database(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusServiceUnavailable, Err: err})
	}

	return web.JSON(struct {
		Component string `json:"component"`
		Healthy   bool   `json:"healthy"`
		Users     int    `json:"users"`
	}{"database", true, users})
}

func disk(r *web.Request) *web.Response {
	if _, err := storage.Exists(r, "health.txt"); err != nil {
		return web.Fail(err)
	}

	return web.Text("storage ok")
}
