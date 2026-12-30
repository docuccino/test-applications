package models

import (
	"fmt"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type TicketStatus string

const (
	TicketOpen     TicketStatus = "open"
	TicketPending  TicketStatus = "pending"
	TicketResolved TicketStatus = "resolved"
	TicketClosed   TicketStatus = "closed"
)

type Channel string

const (
	ChannelEmail Channel = "email"
	ChannelPhone Channel = "phone"
	ChannelWeb   Channel = "web"
)

// A Priority orders the queue. Higher goes first.
type Priority int

const (
	PriorityLow    Priority = 1
	PriorityNormal Priority = 2
	PriorityHigh   Priority = 3
	PriorityUrgent Priority = 4
)

func (p Priority) Label() string {
	switch p {
	case PriorityLow:
		return "low"
	case PriorityHigh:
		return "high"
	case PriorityUrgent:
		return "urgent"
	default:
		return "normal"
	}
}

// Unfinished finds the tickets that somebody still has to work on.
func Unfinished(q *model.Builder[Ticket]) *model.Builder[Ticket] {
	return q.WhereIn("status", []TicketStatus{TicketOpen, TicketPending})
}

// A Contact is who to call back about a ticket.
type Contact struct {
	Name  string  `json:"name"`
	Phone string  `json:"phone"`
	Email *string `json:"email"`
}

// A Ticket is one question from a customer.
type Ticket struct {
	model.Model

	ID        int64  `json:"id"`
	Reference string `json:"reference"`
	// MessageID is of the mail that the ticket was made from.
	MessageID  *string      `json:"-"`
	CustomerID uuid.UUID    `json:"customer_id"`
	TeamID     *int64       `json:"team_id"`
	AssigneeID *int64       `json:"assignee_id"`
	Subject    string       `json:"subject"`
	Body       string       `json:"body"`
	Status     TicketStatus `json:"status" db:",default"`
	Priority   Priority     `json:"priority"`
	Channel    Channel      `json:"channel"`
	DueOn      *date.Date   `json:"due_on"`
	// StatusReason is what somebody said when they changed the status.
	StatusReason *string           `json:"status_reason"`
	Contact      *db.JSON[Contact] `json:"contact"`
	ResolvedAt   *time.Time        `json:"resolved_at"`
	Timestamps
	DeletedAt *time.Time `json:"deleted_at"`

	Customer         *Customer    `json:"customer,omitzero" model:"belongs_to"`
	Team             *Team        `json:"team,omitzero" model:"belongs_to"`
	Assignee         *User        `json:"assignee,omitzero" model:"belongs_to"`
	Comments         []Comment    `json:"comments,omitzero" model:"has_many"`
	CommentsCount    *int         `json:"comments_count,omitzero" model:"count"`
	Rating           *Rating      `json:"rating,omitzero" model:"has_one"`
	Tags             []Tag        `json:"tags,omitzero" model:"morph_to_many,name=taggable"`
	Attachments      []Attachment `json:"attachments,omitzero" model:"morph_many,name=attachable"`
	AttachmentsCount *int         `json:"attachments_count,omitzero" model:"count"`
}

func (*Ticket) attachable() {}

func (t Ticket) IsFinished() bool {
	return t.Status == TicketResolved || t.Status == TicketClosed
}

// Current leaves out the tickets that were deleted. Every relation to a ticket
// has it as its scope.
func (Ticket) Current(q *model.Builder[Ticket]) *model.Builder[Ticket] {
	return q.WhereNull("deleted_at")
}

// Unfinished keeps the tickets that somebody still has to work on.
func (t Ticket) Unfinished(q *model.Builder[Ticket]) *model.Builder[Ticket] {
	return t.Current(q).WhereGroup(Unfinished)
}

// Tickets begins every lookup of a ticket, so that a deleted one is nowhere to
// be found. Only restoring one looks at the others.
func Tickets() *model.Builder[Ticket] {
	return model.Query[Ticket]().Scope(Ticket{}.Current)
}

// Overdue finds the tickets that should have been answered by now.
func Overdue(q *model.Builder[Ticket]) *model.Builder[Ticket] {
	return q.WhereBeforeToday("due_on").WhereIn("status", []TicketStatus{TicketOpen, TicketPending})
}

// TicketReference is the text a customer quotes on the phone.
func TicketReference(number int64) string {
	return fmt.Sprintf("HD-%06d", number)
}
