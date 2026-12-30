package rates

import (
	"strings"

	"go.laravel.com/web"
)

var cents = map[string][]int{
	"EUR": {100},
	"USD": {117, 118},
	"XTS": {},
}

func Show(r *web.Request) *web.Response {
	currency := strings.ToUpper(r.PathValue("currency"))
	rates, ok := cents[currency]
	if !ok {
		return web.Invalid("currency", "We do not know "+currency+".")
	}

	// Deliberate: a currency without rates makes this panic, so that the document
	// has a 500 from a panic too. Laravel recovers from it. A real application
	// checks the length first.
	return web.JSON(map[string]any{"currency": currency, "latest": rates[len(rates)-1]})
}
