package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

// A Credit is prepaid support. A customer buys it first and spends it later.
type Credit struct {
	model.Model

	ID        int64     `json:"id"`
	Holder    string    `json:"holder"`
	Balance   int64     `json:"balance"`
	FrozenBy  *string   `json:"-"`
	Partner   *string   `json:"-"`
	ExpiresOn date.Date `json:"expires_on"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`

	Charges []CreditCharge `json:"charges,omitzero" model:"has_many"`
}

func (c Credit) Expired(ctx context.Context) bool {
	return c.ExpiresOn.Before(date.Of(date.Now(ctx)))
}

// A CreditCharge is an amount in cents that was taken off a credit.
type CreditCharge struct {
	model.Model

	ID        int64     `json:"id"`
	CreditID  int64     `json:"credit_id"`
	Amount    int64     `json:"amount"`
	Reference string    `json:"reference"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"-"`
}
