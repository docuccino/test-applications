package billing

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

// errUnreachable means the payment provider did not answer.
var errUnreachable = errors.New("billing: the payment provider is unreachable")

// ErrAlreadyPaid means there is nothing left to pay on the invoice.
var ErrAlreadyPaid = alreadyPaid{}

type alreadyPaid struct{}

func (alreadyPaid) Error() string   { return "The invoice has already been paid." }
func (alreadyPaid) StatusCode() int { return http.StatusConflict }

// A DeclinedError means the card issuer declined the charge.
type DeclinedError struct {
	Reason string
}

func (e *DeclinedError) Error() string {
	return "The card was declined: " + e.Reason
}

func (e *DeclinedError) StatusCode() int {
	return http.StatusPaymentRequired
}

// A PlanError means the customer's plan does not include what was asked for.
type PlanError struct {
	Plan     models.Plan
	Required models.Plan
}

func (e *PlanError) Error() string {
	return "The " + string(e.Plan) + " plan does not include this."
}

// Respond tells an API client which plan it needs, and sends a browser to the plans.
func (e *PlanError) Respond(r *web.Request) *web.Response {
	if r.ExpectsJSON() {
		return web.JSON(map[string]string{
			"message":       e.Error(),
			"plan":          string(e.Plan),
			"required_plan": string(e.Required),
		}).WithStatus(http.StatusPaymentRequired)
	}

	return web.RedirectRoute("plans")
}
