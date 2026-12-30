package training

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
)

func HoldKey(slot int64) string { return fmt.Sprintf("slots:%d:held", slot) }

// A Holding says who holds a slot, and until when.
type Holding struct {
	User  int64     `json:"user"`
	Until time.Time `json:"until"`
}

// Hold keeps the rest of a slot for one customer while they pay, for a quarter
// of an hour at most. They can do it again, and others have to wait.
func Hold(ctx context.Context, slot, user int64, lasting time.Duration) (time.Time, error) {
	key, holding := HoldKey(slot), Holding{User: user, Until: date.Now(ctx).Add(lasting)}
	for {
		if added, err := cache.Add(ctx, key, holding, lasting); err != nil || added {
			return holding.Until, err
		}
		old, held, err := cache.Get[Holding](ctx, key)
		if err != nil {
			return holding.Until, err
		}
		if !held {
			continue // It ended just now.
		}
		if old.User != user {
			return holding.Until, &HeldError{Until: old.Until}
		}
		if swapped, err := cache.CompareAndSwap(ctx, key, old, holding, lasting); err != nil || swapped {
			return holding.Until, err
		}
	}
}
