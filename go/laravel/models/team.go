package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// A MemberRole is what a user does in one team.
type MemberRole string

const (
	MemberLead  MemberRole = "lead"
	MemberAgent MemberRole = "agent"
)

// TeamSettings hold how a team picks up its work.
type TeamSettings struct {
	AutoAssign   bool              `json:"auto_assign"`
	MaxOpen      int               `json:"max_open"`
	SignatureFor map[string]string `json:"signature_for"`
}

// A Team answers one kind of ticket.
type Team struct {
	model.Model

	ID       int64                 `json:"id"`
	Name     string                `json:"name"`
	Slug     string                `json:"slug"`
	Email    *string               `json:"email"`
	Settings db.JSON[TeamSettings] `json:"settings"`
	Timestamps

	Members      []TeamMember  `json:"members,omitzero" model:"belongs_to_many"`
	MembersCount *int          `json:"members_count,omitzero" model:"count"`
	Tickets      []Ticket      `json:"tickets,omitzero" model:"has_many,scope=Current"`
	TicketsCount *int          `json:"tickets_count,omitzero" model:"count"`
	Comments     []Comment     `json:"comments,omitzero" model:"has_many_through,through=tickets.comments"`
	ServiceLevel *ServiceLevel `json:"service_level,omitzero" model:"has_one"`
}

// A Membership is a row of team_user.
type Membership struct {
	Role      MemberRole `json:"role"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// A TeamMember is a user, with their place in the team.
type TeamMember struct {
	User
	Join Membership `json:"membership" model:"join"`
}
