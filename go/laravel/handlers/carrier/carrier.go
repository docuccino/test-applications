// Package carrier passes on what the network carrier says about its lines.
package carrier

import (
	"net/http"
	"net/url"

	"go.laravel.com/httpclient"
	"go.laravel.com/web"

	"app/services"
)

// Show answers with the response of the service, whatever its status is.
func Show(r *web.Request) *web.Response {
	upstream, err := httpclient.Stream(r, http.MethodGet, services.From(r).CarrierURL+"/lines?region="+url.QueryEscape(r.URL.Query().Get("region")))
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusBadGateway, Message: "The carrier did not answer. Try again in a few minutes.", Err: err})
	}

	return web.Proxy(upstream)
}
