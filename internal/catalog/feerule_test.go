package catalog

import (
	"math"
	"testing"
)

func TestApply(t *testing.T) {
	days := []int{1, 3, 30}
	cases := []struct {
		name string
		rule FeeRule
		want int
	}{
		{"standard", PerDay(5_000, 100_000), 120_000},
		{"vip", PerDay(2_000, 40_000), 48_000},
		{"free", func(int) int { return 0 }, 0},
	}
	for _, tc := range cases {
		if got := apply(tc.rule, days...); got != tc.want {
			t.Errorf("apply(%s, %v...) = %d, want %d", tc.name, days, got, tc.want)
		}
	}
}

func TestApplyNoDays(t *testing.T) {
	if got := apply(PerDay(5_000, 100_000)); got != 0 {
		t.Errorf("apply(standard) = %d, want 0", got)
	}
}

func TestPerDay(t *testing.T) {
	cases := []struct {
		rate, limit, days int
		want              int
	}{
		{2_000, 40_000, -1, 0},
		{2_000, 40_000, 0, 0},
		{2_000, 40_000, 3, 6_000},
		{2_000, 40_000, 20, 40_000},
		{2_000, 40_000, 21, 40_000},
		{2_000, 40_000, math.MaxInt, 40_000},
		{3_000, 10_000, 4, 10_000},
		{0, 40_000, 5, 0},
		{2_000, 0, 5, 0},
	}
	for _, tc := range cases {
		if got := PerDay(tc.rate, tc.limit)(tc.days); got != tc.want {
			t.Errorf("PerDay(%d, %d)(%d) = %d, want %d", tc.rate, tc.limit, tc.days, got, tc.want)
		}
	}
}
