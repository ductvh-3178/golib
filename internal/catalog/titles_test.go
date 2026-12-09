package catalog

import (
	"fmt"
	"slices"
	"testing"
)

func generateBooks(n int) []Book {
	books := make([]Book, n)
	for i := range books {
		books[i] = Book{
			ISBN:      fmt.Sprintf("978604%07d", i),
			Title:     fmt.Sprintf("Sách số %d", i),
			Year:      1900 + i%125,
			Genre:     Genre(i % 4),
			Copies:    1,
			Available: 1,
		}
	}
	return books
}

var thousandBooks = generateBooks(1000)

var titlesSink []string

func TestTitlesGrowAndPreallocAgree(t *testing.T) {
	cases := []struct {
		name  string
		books []Book
	}{
		{"nil", nil},
		{"samples", goLibSamples()},
		{"thousand", thousandBooks},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			grow, pre := TitlesGrow(tc.books), TitlesPrealloc(tc.books)
			if !slices.Equal(grow, pre) {
				t.Fatalf("TitlesGrow = %v, TitlesPrealloc = %v", grow, pre)
			}
			if len(pre) != len(tc.books) || cap(pre) != len(tc.books) {
				t.Errorf("TitlesPrealloc len/cap = %d/%d, want %d/%d", len(pre), cap(pre), len(tc.books), len(tc.books))
			}
			for i, b := range tc.books {
				if pre[i] != b.Title {
					t.Fatalf("titles[%d] = %q, want %q", i, pre[i], b.Title)
				}
			}
		})
	}
}

func TestTitlesPreallocAllocatesOnce(t *testing.T) {
	allocs := testing.AllocsPerRun(100, func() { titlesSink = TitlesPrealloc(thousandBooks) })
	if allocs != 1 {
		t.Errorf("TitlesPrealloc allocs = %v, want 1", allocs)
	}
	if grow := testing.AllocsPerRun(100, func() { titlesSink = TitlesGrow(thousandBooks) }); grow <= allocs {
		t.Errorf("TitlesGrow allocs = %v, want more than TitlesPrealloc's %v", grow, allocs)
	}
}

func TestIndexByISBN(t *testing.T) {
	index := IndexByISBN(goLibSamples())
	if len(index) != 5 {
		t.Fatalf("len(index) = %d, want 5", len(index))
	}
	if i, ok := index["9786041000005"]; !ok || i != 4 {
		t.Errorf("index[9786041000005] = %d, %v; want 4, true", i, ok)
	}
	if _, ok := index["000"]; ok {
		t.Error("index has unknown ISBN 000")
	}
	if n := len(IndexByISBN(nil)); n != 0 {
		t.Errorf("IndexByISBN(nil) has %d keys, want 0", n)
	}
	if got := IndexByISBN(thousandBooks)[thousandBooks[999].ISBN]; got != 999 {
		t.Errorf("index of last generated book = %d, want 999", got)
	}
}

func BenchmarkTitlesGrow(b *testing.B) {
	for b.Loop() {
		titlesSink = TitlesGrow(thousandBooks)
	}
}

func BenchmarkTitlesPrealloc(b *testing.B) {
	for b.Loop() {
		titlesSink = TitlesPrealloc(thousandBooks)
	}
}
