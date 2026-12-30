package agents

import (
	"errors"
	"net/http"

	"go.laravel.com/ai"
	"go.laravel.com/web"
)

// Fail tells the client to come back when the provider is too busy. Anything
// else that goes wrong there is a fault of ours, and stays a 500.
func Fail(err error) *web.Response {
	if _, limited := errors.AsType[*ai.RateLimitedError](err); !limited {
		if _, overloaded := errors.AsType[*ai.OverloadedError](err); !overloaded {
			return web.Fail(err)
		}
	}

	return web.Abortf(http.StatusServiceUnavailable, "The assistant is busy.").WithHeader("Retry-After", "30")
}
