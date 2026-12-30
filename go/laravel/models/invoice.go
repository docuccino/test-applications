package models

import (
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type InvoiceStatus string

const (
	InvoiceDraft InvoiceStatus = "draft"
	InvoiceSent  InvoiceStatus = "sent"
	// InvoicePaying is an invoice whose card is being charged.
	InvoicePaying InvoiceStatus = "paying"
	InvoicePaid   InvoiceStatus = "paid"
	InvoiceVoid   InvoiceStatus = "void"
)

type Invoice struct {
	model.Model

	ID         uuid.UUID       `json:"id"`
	CustomerID uuid.UUID       `json:"customer_id"`
	Number     string          `json:"number"`
	Status     InvoiceStatus   `json:"status"`
	Currency   string          `json:"currency"`
	Total      numeric.Decimal `json:"total"`
	IssuedOn   date.Date       `json:"issued_on"`
	DueOn      date.Date       `json:"due_on"`
	PaidAt     *time.Time      `json:"paid_at"`
	Timestamps

	Customer *Customer     `json:"customer,omitzero" model:"belongs_to"`
	Lines    []InvoiceLine `json:"lines,omitzero" model:"has_many"`
}

type InvoiceLine struct {
	model.Model

	ID          int64           `json:"id"`
	InvoiceID   uuid.UUID       `json:"-"`
	Description string          `json:"description"`
	Quantity    int             `json:"quantity"`
	UnitPrice   numeric.Decimal `json:"unit_price"`
}

// Amount is what the line adds to its invoice.
func (l InvoiceLine) Amount() numeric.Decimal {
	return l.UnitPrice.Mul(numeric.FromInt(int64(l.Quantity)))
}
