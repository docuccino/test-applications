// Package responses holds the shapes that many handlers answer with.
package responses

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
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

// Taken says that a value belongs to something else already, when err is that a
// column is unique. The rules of the form asked before, but of two requests at
// once both hear that the value is free.
func Taken(ctx context.Context, err error, field string) error {
	if !db.IsUniqueViolation(err) {
		return err
	}
	label := lang.Get(ctx, strings.ReplaceAll(field, "_", " "))
	message := lang.Get(ctx, "The :attribute has already been taken.", "attribute", label)

	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}
