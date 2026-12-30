package billing

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/web"
)

// ErrNetworkDown means the issuer did not answer.
var ErrNetworkDown = errors.New("billing: the network is down")

// ErrExpired means the credit is too old to pay with.
var ErrExpired = expired{}

type expired struct{}

func (expired) Error() string   { return "The credit has expired." }
func (expired) StatusCode() int { return http.StatusGone }

// An InsufficientFundsError means the credit holds less than was asked of it.
type InsufficientFundsError struct {
	Balance, Amount int64
}

func (e *InsufficientFundsError) Error() string {
	return fmt.Sprintf("The credit holds %d cents, which is %d short.", e.Balance, e.Amount-e.Balance)
}

// A FrozenError answers for itself, since only a person can help.
type FrozenError struct {
	Ticket string
}

func (e *FrozenError) Error() string { return "the credit is frozen, see " + e.Ticket }

func (e *FrozenError) Respond(*web.Request) *web.Response {
	return web.JSON(map[string]string{
		"frozen": "Call us about this credit.",
		"ticket": e.Ticket,
	}).WithStatus(http.StatusForbidden)
}

// A RefusedError is what the issuer said.
type RefusedError struct {
	Code  string
	After time.Duration
}

func (e *RefusedError) Error() string { return "The issuer refused with code " + e.Code + "." }

func (e *RefusedError) StatusCode() int {
	if e.After > 0 {
		return http.StatusTooManyRequests
	}

	return http.StatusUnprocessableEntity
}

func (e *RefusedError) Header() http.Header {
	header := http.Header{"X-Refusal-Code": {e.Code}}
	if e.After > 0 {
		header.Set("Retry-After", strconv.Itoa(int(e.After.Seconds())))
	}

	return header
}
