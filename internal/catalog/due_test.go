package catalog

import (
	"testing"
	"time"
)

func vnTime(y int, m time.Month, d, hh, mm int) time.Time {
	return time.Date(y, m, d, hh, mm, 0, 0, VN)
}

func TestVNZone(t *testing.T) {
	if _, offset := vnTime(2026, time.October, 8, 12, 0).Zone(); offset != 7*60*60 {
		t.Errorf("VN offset = %ds, want +07:00", offset)
	}
}

func TestDueDate(t *testing.T) {
	cases := []struct {
		name     string
		borrowed time.Time
		want     time.Time
	}{
		{"buổi sáng", vnTime(2026, time.October, 8, 9, 0), vnTime(2026, time.October, 22, 0, 0)},
		{"23:59 vẫn tính ngày mượn", vnTime(2026, time.October, 8, 23, 59), vnTime(2026, time.October, 22, 0, 0)},
		{"18:00 UTC đã là ngày hôm sau ở VN", time.Date(2026, time.October, 7, 18, 0, 0, 0, time.UTC), vnTime(2026, time.October, 22, 0, 0)},
		{"qua tháng và qua năm", vnTime(2026, time.December, 25, 10, 0), vnTime(2027, time.January, 8, 0, 0)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DueDate(tc.borrowed); !got.Equal(tc.want) {
				t.Errorf("DueDate(%v) = %v, want %v", tc.borrowed, got, tc.want)
			}
		})
	}
}

func TestLateFeeOnReturn(t *testing.T) {
	due := DueDate(vnTime(2026, time.October, 8, 10, 0))
	cases := []struct {
		name     string
		returned time.Time
		days     int
		fee      int
	}{
		{"đúng hạn lúc 20:00 ngày hạn", vnTime(2026, time.October, 22, 20, 0), 0, 0},
		{"00:05 ngày hôm sau", vnTime(2026, time.October, 23, 0, 5), 1, 5_000},
		{"trễ 3 ngày", vnTime(2026, time.October, 25, 9, 0), 3, 15_000},
		{"trễ 30 ngày chạm mức trần", vnTime(2026, time.November, 21, 9, 0), 30, 100_000},
		{"17:30 UTC ngày hạn", time.Date(2026, time.October, 22, 17, 30, 0, 0, time.UTC), 1, 5_000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			days, fee := LateDays(due, tc.returned), LateFeeAt(due, tc.returned)
			t.Logf("trả %s: trễ %d ngày, phí %d đ", tc.returned.In(VN).Format("02/01/2006 15:04"), days, fee)
			if days != tc.days || fee != tc.fee {
				t.Errorf("got %d ngày/%d đ, want %d ngày/%d đ", days, fee, tc.days, tc.fee)
			}
		})
	}
}

func TestLateDaysReturnedEarly(t *testing.T) {
	due := vnTime(2026, time.October, 22, 0, 0)
	if got := LateDays(due, vnTime(2026, time.October, 9, 8, 0)); got != 0 {
		t.Errorf("early return = %d days late, want 0", got)
	}
}
