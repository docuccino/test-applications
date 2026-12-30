package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type WebhookEvent string

const (
	EventTicketCreated  WebhookEvent = "ticket.created"
	EventTicketResolved WebhookEvent = "ticket.resolved"
	EventInvoicePaid    WebhookEvent = "invoice.paid"
)

// WebhookEvents are all the events another application can listen for.
var WebhookEvents = []WebhookEvent{EventTicketCreated, EventTicketResolved, EventInvoicePaid}

type Webhook struct {
	model.Model

	ID              int64                       `json:"id"`
	UserID          int64                       `json:"user_id"`
	URL             string                      `json:"url"`
	Secret          string                      `json:"-"`
	Events          db.JSON[[]WebhookEvent]     `json:"events"`
	Headers         *db.JSON[map[string]string] `json:"headers"`
	Active          bool                        `json:"active"`
	LastDeliveredAt *time.Time                  `json:"last_delivered_at"`
	Timestamps
}
