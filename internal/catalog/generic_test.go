package catalog

import (
	"slices"
	"testing"
)

func TestFilterOnShelf(t *testing.T) {
	got := Filter(sampleBooks(), func(b Book) bool { return b.Available > 0 })
	if len(got) != 2 || got[0].Title != "Dế Mèn phiêu lưu ký" || got[1].Title != "Tắt đèn" {
		t.Errorf("Filter(available > 0) = %v, want Dế Mèn and Tắt đèn", bookTitles(got))
	}
}

func TestFilterNoneMatch(t *testing.T) {
	if got := Filter([]int{1, 2}, func(int) bool { return false }); len(got) != 0 {
		t.Errorf("Filter(none) = %v, want empty", got)
	}
}

func TestMapTitles(t *testing.T) {
	got := Map(sampleBooks(), func(b Book) string { return b.Title })
	if !slices.Equal(got, bookTitles(sampleBooks())) {
		t.Errorf("Map(title) = %v", got)
	}
	if got := Map([]int(nil), func(int) int { return 0 }); len(got) != 0 {
		t.Errorf("Map(nil) = %v, want empty", got)
	}
}

func TestMaxOfInts(t *testing.T) {
	cases := []struct {
		in     []int
		want   int
		wantOK bool
	}{
		{[]int{2019, 2023, 2021}, 2023, true},
		{[]int{2023, 2019}, 2023, true},
		{[]int{-5}, -5, true},
		{nil, 0, false},
		{[]int{}, 0, false},
	}
	for _, tc := range cases {
		got, ok := MaxOf(tc.in)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("MaxOf(%v) = %d, %t; want %d, %t", tc.in, got, ok, tc.want, tc.wantOK)
		}
	}
}

func TestMaxOfStrings(t *testing.T) {
	got, ok := MaxOf([]string{"SQL", "Go", "AI"})
	if got != "SQL" || !ok {
		t.Errorf(`MaxOf(["SQL" "Go" "AI"]) = %q, %t; want "SQL", true`, got, ok)
	}
}
