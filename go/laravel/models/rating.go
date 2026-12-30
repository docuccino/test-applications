package models

import "go.laravel.com/model"

// A Rating is what the customer thought of the answer.
type Rating struct {
	model.Model

	ID       int64   `json:"id"`
	TicketID int64   `json:"ticket_id"`
	Score    int     `json:"score"`
	Remark   *string `json:"remark"`
	Timestamps

	Ticket *Ticket `json:"-" model:"belongs_to,scope=Current"`
}
