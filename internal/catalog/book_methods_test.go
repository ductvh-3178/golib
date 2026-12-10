package catalog

import (
	"fmt"
	"testing"
	"time"
)

func TestGenreStringAndValid(t *testing.T) {
	cases := []struct {
		genre Genre
		name  string
		valid bool
	}{
		{Fiction, "Fiction", true},
		{Tech, "Tech", true},
		{Genre(-1), "Genre(-1)", false},
		{Genre(4), "Genre(4)", false},
		{Genre(9), "Genre(9)", false},
	}
	for _, tc := range cases {
		if got := fmt.Sprint(tc.genre); got != tc.name {
			t.Errorf("fmt.Sprint(Genre(%d)) = %q, want %q", int(tc.genre), got, tc.name)
		}
		if got := tc.genre.Valid(); got != tc.valid {
			t.Errorf("Genre(%d).Valid() = %v, want %v", int(tc.genre), got, tc.valid)
		}
	}
}

func TestBookBorrowAndReturn(t *testing.T) {
	b := Book{ID: 1, Title: "Go", Year: 2023, Genre: Tech, Copies: 2, Available: 2}

	var got []bool
	for range 3 {
		got = append(got, b.Borrow())
	}
	if got[0] != true || got[1] != true || got[2] != false {
		t.Errorf("Borrow x3 = %v, want [true true false]", got)
	}
	if b.IsAvailable() || b.Available != 0 {
		t.Errorf("after borrowing all copies: IsAvailable = %v, Available = %d", b.IsAvailable(), b.Available)
	}
	if s := b.String(); s != "#1 Go (2023) [Tech] 0/2" {
		t.Errorf("String() = %q", s)
	}

	for range 3 {
		b.Return()
	}
	if b.Available != 2 || !b.IsAvailable() {
		t.Errorf("Return never exceeds Copies: Available = %d, want 2", b.Available)
	}
}

func TestBookValueReceiverWorksOnCopy(t *testing.T) {
	b := Book{Title: "Số Đỏ", Year: 1936, Copies: 1, Available: 1}
	if got := b.Label(); got != "Số Đỏ (1936)" {
		t.Errorf("Label() = %q", got)
	}
	if got := fmt.Sprint(b); got != "#0 Số Đỏ (1936) [Fiction] 1/1" {
		t.Errorf("fmt.Sprint(book) = %q", got)
	}
}

func TestLoanMarkReturned(t *testing.T) {
	var l Loan
	if l.IsReturned() {
		t.Fatal("new loan reports returned")
	}
	first := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	l.MarkReturned(first)
	if !l.IsReturned() || !l.ReturnedAt.Equal(first) {
		t.Fatalf("after MarkReturned: ReturnedAt = %v, want %v", l.ReturnedAt, first)
	}
	l.MarkReturned(first.Add(time.Hour))
	if !l.ReturnedAt.Equal(first) {
		t.Errorf("second MarkReturned changed ReturnedAt to %v", l.ReturnedAt)
	}
}
