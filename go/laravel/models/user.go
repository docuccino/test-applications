package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

// A Role says what a user of the helpdesk is there to do.
type Role string

const (
	RoleAgent      Role = "agent"
	RoleSupervisor Role = "supervisor"
	RoleBilling    Role = "billing"
	RoleTechnician Role = "technician"
	// RoleCustomer is for the people who sign up at the portal.
	RoleCustomer Role = "customer"
)

// Preferences are the settings a user picks for themselves.
type Preferences struct {
	Theme         string   `json:"theme"`
	Notifications bool     `json:"notifications"`
	Shortcuts     []string `json:"shortcuts"`
}

// A User is somebody who can sign in: the staff of the helpdesk, and its customers.
type User struct {
	model.Model

	ID              int64                                       `json:"id"`
	Name            string                                      `json:"name"`
	Email           string                                      `json:"email"`
	Role            Role                                        `json:"role" db:",default"`
	Admin           bool                                        `json:"admin" db:"is_admin"`
	Timezone        string                                      `json:"timezone" db:",default"`
	Preferences     *db.JSON[Preferences]                       `json:"preferences"`
	AvatarPath      *string                                     `json:"-"`
	TwoFactor       *crypt.Encrypted[auth.TwoFactorCredentials] `json:"-"`
	EmailVerifiedAt *time.Time                                  `json:"email_verified_at"`
	SuspendedAt     *time.Time                                  `json:"suspended_at"`
	Provider        *social.Provider                            `json:"-"`
	ProviderID      *string                                     `json:"-"`
	// SlackID is who presses the buttons in our Slack messages. No route sets
	// it, because whoever could set it could press as somebody else.
	SlackID *string `json:"-"`
	// Screen marks the one account that the screens at the service desks share.
	// No route sets it, because a screen greets whoever has it by name.
	Screen        bool      `json:"-" db:"is_screen"`
	Password      string    `json:"-"`
	RememberToken *string   `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Teams                []Team   `json:"teams,omitzero" model:"belongs_to_many"`
	TeamsCount           *int     `json:"teams_count,omitzero" model:"count"`
	HasTeams             *bool    `json:"teams_exists,omitzero" model:"exists=teams"`
	AssignedTickets      []Ticket `json:"assigned_tickets,omitzero" model:"has_many,foreign_key=assignee_id,scope=Current"`
	AssignedTicketsCount *int     `json:"assigned_tickets_count,omitzero" model:"count"`
	// The unfinished ones have a relation of their own, because OrderByCountDesc
	// takes no condition.
	UnfinishedTickets      []Ticket  `json:"-" model:"has_many,foreign_key=assignee_id,scope=Unfinished"`
	UnfinishedTicketsCount *int      `json:"-" model:"count"`
	Bookings               []Booking `json:"bookings,omitzero" model:"has_many"`
}

var (
	_ auth.TwoFactorAuthenticatable = User{}
	_ auth.MustVerifyEmail          = User{}
)

// IsStaff tells the people who work here from the customers.
func (u User) IsStaff() bool { return u.Role != RoleCustomer }

// Staff finds them.
func Staff(q *model.Builder[User]) *model.Builder[User] {
	return q.Where("role", "!=", RoleCustomer)
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) TwoFactorCredentials() *auth.TwoFactorCredentials {
	if u.TwoFactor == nil {
		return nil
	}

	return &u.TwoFactor.Value
}

func (u User) TwoFactorAccount() string { return u.Email }

func (u User) FeatureScope() string { return "user:" + u.AuthIdentifier() }

func (u User) MailAddress() mail.Address { return mail.Address{Name: u.Name, Email: u.Email} }

func (u User) EmailForVerification() string { return u.Email }

func (u User) HasVerifiedEmail() bool { return u.EmailVerifiedAt != nil }

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
