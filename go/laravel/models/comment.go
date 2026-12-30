package models

import (
	"go.laravel.com/model"
)

// A Comment is one message on a ticket.
type Comment struct {
	model.Model

	ID       int64  `json:"id"`
	TicketID int64  `json:"ticket_id"`
	UserID   int64  `json:"author_id"`
	Body     string `json:"body"`
	Internal bool   `json:"internal"`
	Timestamps

	Ticket      *Ticket      `json:"ticket,omitzero" model:"belongs_to,scope=Current"`
	User        *User        `json:"author,omitzero" model:"belongs_to"`
	Attachments []Attachment `json:"attachments,omitzero" model:"morph_many,name=attachable"`
}

func (*Comment) attachable() {}

// Comments begins every lookup of a comment. Those on a deleted ticket went with it.
func Comments() *model.Builder[Comment] {
	return model.Query[Comment]().Has("ticket")
}
