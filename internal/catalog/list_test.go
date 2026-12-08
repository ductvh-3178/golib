package catalog

import (
	"slices"
	"testing"
)

func goSQLBooks() List[Book] {
	return List[Book]{
		{ISBN: "1", Title: "Go", Year: 2023, Copies: 1, Available: 1},
		{ISBN: "2", Title: "SQL", Year: 2019, Copies: 1, Available: 0},
	}
}

func TestListMapInferred(t *testing.T) {
	got := goSQLBooks().Map(func(b Book) string { return b.Title })
	if !slices.Equal(got, List[string]{"Go", "SQL"}) {
		t.Errorf("Map(title) = %v, want [Go SQL]", got)
	}
}

func TestListMapExplicit(t *testing.T) {
	got := goSQLBooks().Map[string](func(b Book) string { return b.Title })
	if !slices.Equal(got, List[string]{"Go", "SQL"}) {
		t.Errorf("Map[string](title) = %v, want [Go SQL]", got)
	}
}

func TestListFilterThenMap(t *testing.T) {
	got := goSQLBooks().
		Filter(func(b Book) bool { return b.Available > 0 }).
		Map(func(b Book) int { return b.Year })
	if !slices.Equal(got, List[int]{2023}) {
		t.Errorf("Filter.Map = %v, want [2023]", got)
	}
}

func TestSumVND(t *testing.T) {
	if got := Sum([]VND{5000, 15000, 100000}...); got != VND(120000) {
		t.Errorf("Sum(VND) = %d, want 120000", got)
	}
	lateFees := Map([]int{1, 3, 30}, func(d int) VND { return VND(LateFee(d)) })
	if got := Sum(lateFees...); got != VND(120000) {
		t.Errorf("Sum(late fees for 1, 3, 30 days) = %d, want 120000", got)
	}
}

func TestSumOtherNumbers(t *testing.T) {
	if got := Sum[int](); got != 0 {
		t.Errorf("Sum() = %d, want 0", got)
	}
	if got := Sum(1.5, 2.25); got != 3.75 {
		t.Errorf("Sum(1.5, 2.25) = %v, want 3.75", got)
	}
}
