package shelf

import (
	"slices"
	"testing"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func testShelf() Shelf {
	return Shelf{
		{ID: 1, Title: "Go", Year: 2015, Genre: catalog.Tech, Copies: 2, Available: 1},
		{ID: 2, Title: "Dế Mèn phiêu lưu ký", Year: 1941, Genre: catalog.Fiction, Copies: 1, Available: 1},
		{ID: 3, Title: "C", Year: 1978, Genre: catalog.Tech, Copies: 1, Available: 0},
		{ID: 4, Title: "Rust", Year: 2018, Genre: catalog.Tech, Copies: 3, Available: 3},
	}
}

func techOnShelf(b catalog.Book) bool { return b.Genre == catalog.Tech && b.IsAvailable() }

func TestShelfFilterThenMap(t *testing.T) {
	s := testShelf()
	backup := slices.Clone(s)
	tech := s.Filter(techOnShelf)

	titles := tech.Map(func(b catalog.Book) string { return b.Title })
	years := Shelf.Map[int](tech, func(b catalog.Book) int { return b.Year })

	if want := []string{"Go", "Rust"}; !slices.Equal(titles, want) {
		t.Errorf("titles = %v, want %v", titles, want)
	}
	if want := []int{2015, 2018}; !slices.Equal(years, want) {
		t.Errorf("years = %v, want %v", years, want)
	}
	if !slices.Equal(s, backup) {
		t.Errorf("Filter changed the original shelf")
	}
}

func TestShelfEmptyResults(t *testing.T) {
	none := testShelf().Filter(func(catalog.Book) bool { return false })
	if none == nil || len(none) != 0 {
		t.Errorf("Filter keeping nothing = %#v, want empty non-nil", none)
	}
	ids := Shelf(nil).Map(func(b catalog.Book) int { return b.ID })
	if ids == nil || len(ids) != 0 {
		t.Errorf("Map on nil shelf = %#v, want empty non-nil", ids)
	}
}
