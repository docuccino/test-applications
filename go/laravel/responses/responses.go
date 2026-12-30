// Package responses holds the shapes that many handlers answer with.
package responses

import (
	"net/http"

	"go.laravel.com/web"
)

// An Envelope puts a value under a data key, with facts about it beside it.
type Envelope[T any] struct {
	Data T     `json:"data"`
	Meta *Meta `json:"meta,omitzero"`
}

type Meta struct {
	Count   int    `json:"count"`
	Message string `json:"message,omitzero"`
}

// Data answers with one value in an envelope.
func Data[T any](value T) *web.Response {
	return web.JSON(Envelope[T]{Data: value})
}

// List answers with all of a short list, and how long it is.
func List[T any](items []T) *web.Response {
	return web.JSON(Envelope[[]T]{Data: items, Meta: &Meta{Count: len(items)}})
}

// Accepted answers a request whose work was queued.
func Accepted(value any) *web.Response {
	return web.JSON(value).WithStatus(http.StatusAccepted)
}
