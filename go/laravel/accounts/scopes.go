package accounts

// Scopes are what a token may be allowed to do. A token without any may do all
// that its owner may.
var Scopes = []string{
	"tickets:read", "tickets:write",
	"customers:read", "customers:write",
	"articles:write",
	"billing:read", "billing:write",
	"devices:read", "devices:write", "loans",
	"webhooks:manage", "admin",
}
