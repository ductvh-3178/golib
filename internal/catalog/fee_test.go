package catalog

import (
	"fmt"
	"math"
	"testing"
)

func TestLateFee(t *testing.T) {
	cases := []struct {
		days int
		want int
	}{
		{-3, 0},
		{0, 0},
		{1, 5_000},
		{19, 95_000},
		{20, 100_000},
		{45, 100_000},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("days=%d", tc.days), func(t *testing.T) {
			if got := LateFee(tc.days); got != tc.want {
				t.Errorf("LateFee(%d) = %d, want %d", tc.days, got, tc.want)
			}
		})
	}
}

func TestLateFeeHugeDaysDoesNotOverflow(t *testing.T) {
	if got := LateFee(math.MaxInt); got != 100_000 {
		t.Errorf("LateFee(MaxInt) = %d, want 100000", got)
	}
}

func TestTotalLateFee(t *testing.T) {
	cases := []struct {
		days []int
		want int
	}{
		{nil, 0},
		{[]int{0, -1}, 0},
		{[]int{0, 2, -1, 30}, 110_000},
	}
	for _, tc := range cases {
		if got := TotalLateFee(tc.days...); got != tc.want {
			t.Errorf("TotalLateFee(%v...) = %d, want %d", tc.days, got, tc.want)
		}
	}
}

func TestFeeInfo(t *testing.T) {
	cases := []struct {
		days       int
		wantFee    int
		wantCapped bool
	}{
		{-1, 0, false},
		{0, 0, false},
		{20, 100_000, false},
		{21, 100_000, true},
		{25, 100_000, true},
		{math.MaxInt, 100_000, true},
	}
	for _, tc := range cases {
		fee, capped := FeeInfo(tc.days)
		if fee != tc.wantFee || capped != tc.wantCapped {
			t.Errorf("FeeInfo(%d) = (%d, %t), want (%d, %t)", tc.days, fee, capped, tc.wantFee, tc.wantCapped)
		}
	}
}

func TestTotalFine(t *testing.T) {
	if got := TotalFine(); got != 0 {
		t.Errorf("TotalFine() = %d, want 0", got)
	}
	if got := TotalFine(5_000, 15_000); got != 20_000 {
		t.Errorf("TotalFine(5000, 15000) = %d, want 20000", got)
	}
	fees := []int{5_000, 15_000, 100_000}
	if got := TotalFine(fees...); got != 120_000 {
		t.Errorf("TotalFine(fees...) = %d, want 120000", got)
	}
}
