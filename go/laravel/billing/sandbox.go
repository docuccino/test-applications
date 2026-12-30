package billing

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sync"

	"go.laravel.com/numeric"
)

// Sandbox is a gateway that moves no money. It keeps to all that a [Gateway]
// promises, and its test cards fail the way real cards do.
type Sandbox struct {
	mu sync.Mutex
	// answered has what came of each key, until the application stops.
	answered map[string]answer
}

type answer struct {
	amount, currency, transaction string
	err                           error
}

func NewSandbox() *Sandbox { return &Sandbox{answered: map[string]answer{}} }

func (s *Sandbox) Charge(_ context.Context, key, token string, amount numeric.Decimal, currency string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if first, found := s.answered[key]; found {
		if first.amount != amount.String() || first.currency != currency {
			return "", errors.New("billing: the key was used for another payment")
		}

		return first.transaction, first.err
	}

	sum := sha256.Sum256([]byte(key))
	first := answer{amount: amount.String(), currency: currency, transaction: "txn_" + hex.EncodeToString(sum[:12])}
	if token == "tok_declined" {
		first.transaction, first.err = "", &DeclinedError{Reason: "insufficient funds"}
	}
	s.answered[key] = first
	if token == "tok_timeout" {
		// The money is taken, but nobody hears of it before asking again.
		return "", errUnreachable
	}

	return first.transaction, first.err
}
