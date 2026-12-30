package accounts

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

// Technician lets only technicians change the devices and the courses.
type Technician struct{}

func (Technician) Handle(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user == nil || user.Role != models.RoleTechnician {
		return web.Abortf(http.StatusForbidden, "Only technicians can do this.")
	}

	return next(r)
}
