package ticketing

import (
	"errors"
	"fmt"
	"net/http"

	"app/models"
)

// ErrSuspended means the agent can't take on work.
var ErrSuspended = errors.New("the agent is suspended")

// ErrQueueFull means the team has as many open tickets as it can handle.
var ErrQueueFull = queueFull{}

type queueFull struct{}

func (queueFull) Error() string   { return "The team can't take any more tickets." }
func (queueFull) StatusCode() int { return http.StatusTooManyRequests }

// A TransitionError means a ticket can't go from one status to the other.
type TransitionError struct {
	From, To models.TicketStatus
}

func (e *TransitionError) Error() string {
	return fmt.Sprintf("A ticket can't go from %s to %s.", e.From, e.To)
}

func (e *TransitionError) StatusCode() int {
	return http.StatusConflict
}
