// Package problems answers the errors of billing in one shape, the problem
// details of RFC 9457.
package problems

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/billing"
)

const (
	contentType = "application/problem+json"
	docs        = "https://example.com/problems/"
)

// A Problem is what a client gets instead of what it asked for.
type Problem struct {
	Type     string      `json:"type"`
	Title    string      `json:"title"`
	Status   int         `json:"status"`
	Detail   string      `json:"detail,omitempty"`
	Instance string      `json:"instance"`
	Balance  *int64      `json:"balance,omitempty"`
	Invalid  []Violation `json:"invalid_params,omitempty"`
}

type Violation struct {
	Name    string   `json:"name"`
	Reasons []string `json:"reasons"`
}

// types are the statuses that mean the same thing everywhere in billing.
var types = map[int]string{
	http.StatusNotFound:         "not-found",
	http.StatusMethodNotAllowed: "method-not-allowed",
	http.StatusConflict:         "conflict",
	http.StatusTooManyRequests:  "slow-down",
}

// Covers tells whether the request is for billing.
func Covers(r *web.Request) bool {
	return r.Is("api/invoices", "api/invoices/*", "api/credits", "api/credits/*", "api/rates/*", "api/terminals/*")
}

func Render(r *web.Request, err error) *web.Response {
	if !r.ExpectsJSON() {
		return nil
	}

	problem := Problem{Status: web.StatusOf(err), Instance: r.URL.Path}

	if funds, ok := errors.AsType[*billing.InsufficientFundsError](err); ok {
		problem.Type = docs + "insufficient-funds"
		problem.Title = "Not enough on the credit"
		problem.Status = http.StatusPaymentRequired
		problem.Detail = funds.Error()
		problem.Balance = &funds.Balance

		return respond(problem)
	}

	var invalid *web.InputError
	if errors.As(err, &invalid) {
		problem.Type = docs + "invalid-params"
		problem.Title = "Some of what you sent is not right"
		for name, reasons := range invalid.Fields.All() {
			problem.Invalid = append(problem.Invalid, Violation{name, reasons})
		}

		return respond(problem)
	}

	if _, ok := err.(web.Responder); ok {
		return nil
	}

	if missing := new(db.NotFoundError); errors.As(err, &missing) {
		problem.Detail = "There is no such " + strings.TrimSuffix(missing.Table, "s") + "."
	}

	name, known := types[problem.Status]
	if !known {
		return nil
	}
	problem.Type = docs + name
	problem.Title = http.StatusText(problem.Status)
	if problem.Detail == "" {
		problem.Detail = web.PublicMessage(r, err)
	}

	res := respond(problem)
	if failure, ok := errors.AsType[*web.Error](err); ok {
		// Such as Allow, which a 405 has to have.
		for name := range failure.Header {
			res = res.WithHeader(name, failure.Header.Get(name))
		}
	}

	return res
}

func respond(problem Problem) *web.Response {
	return web.JSON(problem).WithStatus(problem.Status).WithHeader("Content-Type", contentType)
}

// Finish has the last word on every error response, whoever rendered it.
func Finish(r *web.Request, res *web.Response, err error) *web.Response {
	res = res.WithHeader("Cache-Control", "no-store")

	// The old terminals treat every other status as a broken line, and dial again.
	if r.Is("api/legacy/*") {
		return res.WithBody(web.JSON(map[string]any{
			"ok":    false,
			"code":  res.Status,
			"error": message(r, res.Status, err),
		})).WithHeader("Content-Type", "application/json").WithStatus(http.StatusOK)
	}

	if res.Status >= http.StatusInternalServerError && Covers(r) && r.ExpectsJSON() {
		problem := Problem{Type: "about:blank", Title: http.StatusText(res.Status), Status: res.Status, Instance: r.URL.Path}
		if said := message(r, res.Status, err); said != serverError {
			problem.Detail = said
		}

		return res.WithBody(web.JSON(problem)).WithHeader("Content-Type", contentType)
	}

	return reworded(r, res, err)
}
