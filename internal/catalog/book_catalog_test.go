package catalog

import (
	"errors"
	"testing"
)

func goLibSamples() []Book {
	return []Book{
		{ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Author: "Tô Hoài", Year: 1941, Genre: Fiction, Copies: 2, Available: 2},
		{ISBN: "9786041000002", Title: "Vũ trụ", Author: "Carl Sagan", Year: 2020, Genre: Science, Copies: 1, Available: 0},
		{ISBN: "9786041000003", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Genre: Fiction, Copies: 3, Available: 1},
		{ISBN: "9786041000004", Title: "Đại Việt sử ký", Author: "Ngô Sĩ Liên", Year: 1479, Genre: History, Copies: 1, Available: 1},
		{ISBN: "9786041000005", Title: "Go", Author: "Alan Donovan", Year: 2023, Genre: Tech, Copies: 2, Available: 2},
	}
}

func sampleCatalog(t *testing.T) *Catalog {
	t.Helper()
	c := NewCatalog()
	for _, b := range goLibSamples() {
		if err := c.Add(b); err != nil {
			t.Fatalf("Add(%s) = %v", b.ISBN, err)
		}
	}
	return c
}

func TestCatalogSteps(t *testing.T) {
	c := sampleCatalog(t)
	if c.Len() != 5 {
		t.Fatalf("Len after loading samples = %d, want 5", c.Len())
	}

	steps := []struct {
		name      string
		do        func() (bool, error)
		wantOK    bool
		wantErr   error
		wantLen   int
		wantTitle string
		findISBN  string
	}{
		{
			name:     "add duplicate ISBN",
			do:       func() (bool, error) { return false, c.Add(Book{ISBN: "9786041000001", Title: "bản trùng"}) },
			wantErr:  ErrDuplicate,
			wantLen:  5,
			findISBN: "9786041000001", wantTitle: "Dế Mèn phiêu lưu ký",
		},
		{
			name:    "remove second book",
			do:      func() (bool, error) { return c.Remove("9786041000002"), nil },
			wantOK:  true,
			wantLen: 4,
		},
		{
			name:    "remove missing ISBN",
			do:      func() (bool, error) { return c.Remove("000"), nil },
			wantLen: 4,
		},
		{
			name:     "removed book is gone",
			do:       func() (bool, error) { _, ok := c.Find("9786041000002"); return ok, nil },
			wantLen:  4,
			findISBN: "9786041000003", wantTitle: "Số Đỏ",
		},
		{
			name:     "find fifth book after removal",
			do:       func() (bool, error) { _, ok := c.Find("9786041000005"); return ok, nil },
			wantOK:   true,
			wantLen:  4,
			findISBN: "9786041000005", wantTitle: "Go",
		},
	}
	for _, s := range steps {
		t.Run(s.name, func(t *testing.T) {
			ok, err := s.do()
			if !errors.Is(err, s.wantErr) {
				t.Errorf("err = %v, want %v", err, s.wantErr)
			}
			if ok != s.wantOK {
				t.Errorf("ok = %v, want %v", ok, s.wantOK)
			}
			if c.Len() != s.wantLen {
				t.Errorf("Len = %d, want %d", c.Len(), s.wantLen)
			}
			if s.findISBN == "" {
				return
			}
			b, found := c.Find(s.findISBN)
			if !found || b.Title != s.wantTitle || b.ISBN != s.findISBN {
				t.Errorf("Find(%s) = %+v, %v; want title %q", s.findISBN, b, found, s.wantTitle)
			}
		})
	}
}

func TestCatalogFindOnEmpty(t *testing.T) {
	c := NewCatalog()
	if b, ok := c.Find("9786041000001"); ok || b != (Book{}) {
		t.Errorf("Find on empty catalog = %+v, %v; want zero, false", b, ok)
	}
	if c.Remove("9786041000001") {
		t.Error("Remove on empty catalog = true, want false")
	}
}
