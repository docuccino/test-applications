package training

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
)

func HoldKey(slot int64) string { return fmt.Sprintf("slots:%d:held", slot) }

// Hold keeps the rest of a slot for one customer while they pay, for a quarter
// of an hour at most.
func Hold(ctx context.Context, slot int64, lasting time.Duration) (time.Time, error) {
	until := date.Now(ctx).Add(lasting)

	return until, cache.Put(ctx, HoldKey(slot), until, lasting)
}
