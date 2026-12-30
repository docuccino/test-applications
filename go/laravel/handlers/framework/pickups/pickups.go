// Package pickups sends a courier for a device.
package pickups

import (
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/model"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"app/models"
	"app/workflows"
)

// Store starts a pickup. It answers with a link for the customer, and one that
// the courier's system sends the parcel to. Laravel serves both.
func Store(r *web.Request) *web.Response {
	device, err := model.FromRoute[models.Device](r)
	if err != nil {
		return web.Fail(err)
	}

	pickup := workflows.Pickup{DeviceID: device.ID, Key: uuid.NewV7().String()}
	if _, err := workflow.ClaimToken(pickup.Confirmed()).ClaimToken(pickup.Collected()).Start(r, pickup); err != nil {
		return web.Fail(err)
	}

	confirm, err := workflow.ResumeURL(r, pickup.Confirmed(), true, workflow.Expires(3*24*time.Hour))
	if err != nil {
		return web.Fail(err)
	}
	collected, err := workflow.WebhookURL(r, pickup.Collected(), workflow.Expires(7*24*time.Hour))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"confirm_url": confirm, "courier_url": collected}).WithStatus(http.StatusAccepted)
}
