package remind

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestLoop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		var calls atomic.Int32
		var last time.Time
		done := make(chan struct{})
		start := time.Now()
		go func() {
			defer close(done)
			Loop(ctx, time.Hour, func(now time.Time) {
				calls.Add(1)
				last = now
			})
		}()

		synctest.Sleep(3*time.Hour + time.Minute)
		if got := calls.Load(); got != 3 {
			t.Errorf("check ran %d times after 3h01m, want 3", got)
		}

		cancel()
		<-done
		if want := start.Add(3 * time.Hour); !last.Equal(want) {
			t.Errorf("last tick at %v, want %v", last.Sub(start), want.Sub(start))
		}
		synctest.Sleep(5 * time.Hour)
		if got := calls.Load(); got != 3 {
			t.Errorf("check ran %d times after cancel, want 3", got)
		}
	})
}

func TestDueSoon(t *testing.T) {
	now := time.Date(2026, time.October, 20, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		due  time.Time
		want bool
	}{
		{"đã quá hạn", now.Add(-time.Minute), false},
		{"còn 36 giờ", now.Add(36 * time.Hour), true},
		{"còn 72 giờ", now.Add(72 * time.Hour), false},
		{"đúng lúc này", now, true},
		{"còn đúng 48 giờ", now.Add(48 * time.Hour), true},
		{"còn 48 giờ 1 giây", now.Add(48*time.Hour + time.Second), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DueSoon(tc.due, now, 48*time.Hour); got != tc.want {
				t.Errorf("DueSoon(now%+v) = %v, want %v", tc.due.Sub(now), got, tc.want)
			}
		})
	}
}
