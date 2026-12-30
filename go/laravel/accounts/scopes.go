package accounts

import (
	"context"

	"go.laravel.com/auth"
)

// Scopes are what a token may be allowed to do. A token without any may do all
// that its owner may. Each route names the scope it needs. Those that need none
// are in tests/feature/scopes_test.go, with the reason.
var Scopes = []string{
	"account",
	"tickets:read", "tickets:write",
	"customers:read", "customers:write",
	"teams:read", "teams:write",
	"articles:write",
	"billing:read", "billing:write",
	"devices:read", "devices:write", "loans",
	"bookings", "questions",
	"webhooks:manage", "admin",
}

// CanRead tells whether the token of a request may read a kind of thing, such
// as "tickets". A token that may write it may read it too.
func CanRead(ctx context.Context, kind string) bool {
	return auth.TokenCan(ctx, kind) || auth.TokenCan(ctx, kind+":read") || auth.TokenCan(ctx, kind+":write")
}

// kinds are the relations that need a scope of their own.
var kinds = map[string]string{
	"customer":      "customers",
	"latest_ticket": "tickets",
	"ticket":        "tickets",
	"team":          "teams",
	"device":        "devices",
	"current_loan":  "loans",
}

// Readable leaves out the relations that the token may not read. Otherwise an
// answer would show what the route of that thing refuses.
func Readable(ctx context.Context, relations ...string) []string {
	var readable []string
	for _, relation := range relations {
		if kind, limited := kinds[relation]; !limited || CanRead(ctx, kind) {
			readable = append(readable, relation)
		}
	}

	return readable
}
