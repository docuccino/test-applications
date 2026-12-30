package models

import (
	"uuid"

	"go.laravel.com/model"
)

// Attachable is a model that files hang on: a *Ticket, a *Comment or an *Article.
type Attachable interface{ attachable() }

type Attachment struct {
	model.Model

	ID             uuid.UUID `json:"id"`
	AttachableType string    `json:"attachable_type"`
	AttachableID   int64     `json:"attachable_id"`
	Name           string    `json:"name"`
	Path           string    `json:"-"`
	ContentType    string    `json:"content_type"`
	Size           int64     `json:"size"`
	Timestamps

	Attachable Attachable `json:"attachable,omitzero" model:"morph_to"`
}
