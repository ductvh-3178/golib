package catalog

import (
	"maps"
	"slices"
	"testing"
)

func TestCatalogCountByGenre(t *testing.T) {
	c := sampleCatalog(t)
	want := map[Genre]int{Fiction: 2, Science: 1, History: 1, Tech: 1}
	if got := c.CountByGenre(); !maps.Equal(got, want) {
		t.Errorf("CountByGenre = %v, want %v", got, want)
	}

	c.Remove("9786041000002")
	want = map[Genre]int{Fiction: 2, History: 1, Tech: 1}
	if got := c.CountByGenre(); !maps.Equal(got, want) {
		t.Errorf("CountByGenre after removing Science book = %v, want %v", got, want)
	}
}

func TestCatalogGroupByGenre(t *testing.T) {
	groups := sampleCatalog(t).GroupByGenre()
	if len(groups) != 4 {
		t.Errorf("GroupByGenre has %d genres, want 4", len(groups))
	}
	fiction := groups[Fiction]
	if got, want := bookTitles(fiction), []string{"Dế Mèn phiêu lưu ký", "Số Đỏ"}; !slices.Equal(got, want) {
		t.Errorf("GroupByGenre()[Fiction] = %v, want %v", got, want)
	}
	if got := bookTitles(groups[Tech]); !slices.Equal(got, []string{"Go"}) {
		t.Errorf("GroupByGenre()[Tech] = %v, want [Go]", got)
	}
}

func TestCatalogGenreReportOnEmpty(t *testing.T) {
	c := NewCatalog()
	if n := len(c.CountByGenre()); n != 0 {
		t.Errorf("CountByGenre on empty catalog has %d keys, want 0", n)
	}
	if n := len(c.GroupByGenre()); n != 0 {
		t.Errorf("GroupByGenre on empty catalog has %d keys, want 0", n)
	}
}

func TestGenreName(t *testing.T) {
	cases := []struct {
		genre Genre
		want  string
	}{
		{Fiction, "Fiction"},
		{Science, "Science"},
		{History, "History"},
		{Tech, "Tech"},
		{Genre(9), "Genre(9)"},
	}
	for _, tc := range cases {
		if got := genreName(tc.genre); got != tc.want {
			t.Errorf("genreName(%d) = %q, want %q", int(tc.genre), got, tc.want)
		}
		if got := tc.genre.String(); got != tc.want {
			t.Errorf("Genre(%d).String() = %q, want %q", int(tc.genre), got, tc.want)
		}
	}
}
