package catalog

import (
	"slices"
	"testing"
)

func TestCatalogSortedByYear(t *testing.T) {
	c := sampleCatalog(t)
	got := c.SortedByYear()

	want := []string{"Go", "Vũ trụ", "Dế Mèn phiêu lưu ký", "Số Đỏ", "Đại Việt sử ký"}
	if titles := bookTitles(got); !slices.Equal(titles, want) {
		t.Errorf("SortedByYear titles = %v, want %v", titles, want)
	}
	if first := c.books[0].Title; first != "Dế Mèn phiêu lưu ký" {
		t.Errorf("catalog order changed: first = %q, want Dế Mèn phiêu lưu ký", first)
	}
	if !slices.Equal(c.books, goLibSamples()) {
		t.Errorf("catalog order changed after SortedByYear: %v", bookTitles(c.books))
	}

	got[0].Title = "đã sửa"
	if b, _ := c.Find("9786041000005"); b.Title != "Go" {
		t.Errorf("editing the sorted copy changed the catalog: %q", b.Title)
	}
}

func TestCatalogSortedByYearTieBreaksOnTitle(t *testing.T) {
	c := NewCatalog()
	for _, b := range []Book{
		{ISBN: "1", Title: "Chí Phèo", Year: 1941},
		{ISBN: "2", Title: "Bỉ vỏ", Year: 1938},
		{ISBN: "3", Title: "An", Year: 1941},
	} {
		if err := c.Add(b); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"An", "Chí Phèo", "Bỉ vỏ"}
	if got := bookTitles(c.SortedByYear()); !slices.Equal(got, want) {
		t.Errorf("SortedByYear = %v, want %v", got, want)
	}
}

func TestCatalogByAuthor(t *testing.T) {
	c := sampleCatalog(t)
	samples := goLibSamples()
	cases := []struct {
		name   string
		author string
		want   []Book
	}{
		{"single match", "Tô Hoài", []Book{samples[0]}},
		{"another author", "Vũ Trọng Phụng", []Book{samples[2]}},
		{"no match", "không có", []Book{}},
		{"empty name", "", []Book{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := c.ByAuthor(tc.author)
			if got == nil {
				t.Fatalf("ByAuthor(%q) returned nil, want non-nil slice", tc.author)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("ByAuthor(%q) len = %d, want %d", tc.author, len(got), len(tc.want))
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("ByAuthor(%q)[%d] = %+v, want %+v", tc.author, i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestCatalogByAuthorCollectsAllBooks(t *testing.T) {
	c := sampleCatalog(t)
	extra := Book{ISBN: "9786041000006", Title: "Vợ chồng A Phủ", Author: "Tô Hoài", Year: 1952, Genre: Fiction}
	if err := c.Add(extra); err != nil {
		t.Fatal(err)
	}
	got := c.ByAuthor("Tô Hoài")
	if len(got) != 2 || got[0] != goLibSamples()[0] || got[1] != extra {
		t.Errorf("ByAuthor(Tô Hoài) = %v, want Dế Mèn then Vợ chồng A Phủ", bookTitles(got))
	}
}
