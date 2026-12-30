package models

import (
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type Plan string

const (
	PlanFree     Plan = "free"
	PlanStandard Plan = "standard"
	PlanPremium  Plan = "premium"
)

// An Address is where a customer gets their post.
type Address struct {
	Line1      string  `json:"line1"`
	Line2      *string `json:"line2"`
	City       string  `json:"city"`
	PostalCode string  `json:"postal_code"`
	Country    string  `json:"country"`
}

// A Customer is a person or a company that asks for help.
type Customer struct {
	model.Model

	ID            uuid.UUID       `json:"id"`
	Name          string          `json:"name"`
	Email         string          `json:"email"`
	Phone         *string         `json:"phone"`
	Website       *string         `json:"website"`
	Plan          Plan            `json:"plan"`
	CreditLimit   numeric.Decimal `json:"credit_limit"`
	CustomerSince *date.Date      `json:"customer_since"`
	Address       Address         `json:"address" db:",embed"`
	InternalNotes *string         `json:"-"`
	Timestamps
	DeletedAt *time.Time `json:"deleted_at"`

	Tickets        []Ticket         `json:"tickets,omitzero" model:"has_many,scope=Current"`
	TicketsCount   *int             `json:"tickets_count,omitzero" model:"count"`
	LatestTicket   *Ticket          `json:"latest_ticket,omitzero" model:"has_one,of_many=latest,scope=Current"`
	Invoices       []Invoice        `json:"invoices,omitzero" model:"has_many"`
	InvoicesCount  *int             `json:"invoices_count,omitzero" model:"count"`
	HasTickets     *bool            `json:"tickets_exists,omitzero" model:"exists=tickets"`
	LargestInvoice *numeric.Decimal `json:"largest_invoice,omitzero" model:"max=invoices.total"`
	HasInvoices    *bool            `json:"has_invoices,omitzero" model:"exists=invoices"`
}

// Customers begins every lookup of a customer, and leaves out those that were
// deleted. Their old tickets and invoices still show who they were.
func Customers() *model.Builder[Customer] {
	return model.Query[Customer]().WhereNull("deleted_at")
}
