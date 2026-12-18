// Package remind runs periodic due-date checks.
package remind

import (
	"context"
	"time"
)

// Loop calls check with the tick time every interval until ctx is done.
// every must be positive.
func Loop(ctx context.Context, every time.Duration, check func(now time.Time)) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			check(now)
		}
	}
}

// DueSoon reports whether due is still ahead of now by at most within.
// Something already past due is overdue, not due soon.
func DueSoon(due, now time.Time, within time.Duration) bool {
	left := due.Sub(now)
	return left >= 0 && left <= within
}
