package billing

import (
	"context"
	"strings"

	"go.laravel.com/numeric"
)

// Sandbox is a gateway that moves no money. Its test cards fail the way real cards do.
type Sandbox struct{}

func (Sandbox) Charge(_ context.Context, _, token string, _ numeric.Decimal, _ string) (string, error) {
	switch token {
	case "tok_declined":
		return "", &DeclinedError{Reason: "insufficient funds"}
	case "tok_timeout":
		return "", errUnreachable
	}

	return "txn_" + strings.TrimPrefix(token, "tok_"), nil
}
