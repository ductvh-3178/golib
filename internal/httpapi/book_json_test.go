package httpapi

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func TestBookJSON(t *testing.T) {
	borrowed := time.Date(2026, 10, 8, 9, 30, 0, 0, catalog.VN)
	returned := borrowed.Add(48 * time.Hour)
	loan := catalog.Loan{ID: 7, BookID: 1, MemberID: 2, BorrowedAt: borrowed, DueAt: catalog.DueDate(borrowed)}
	returnedLoan := loan
	returnedLoan.ReturnedAt = &returned

	cases := []struct {
		name string
		v    any
		want string
	}{
		{"sách đủ trường", catalog.Book{ID: 1, ISBN: "9780134190440", Title: "The Go Programming Language", Author: "Donovan, Kernighan", Year: 2015, Genre: catalog.Tech, Copies: 2, Available: 1},
			`{"id":1,"isbn":"9780134190440","title":"The Go Programming Language","author":"Donovan, Kernighan","year":2015,"genre":"tech","copies":2,"available":1}`},
		{"sách thiếu author và year", catalog.Book{ID: 2, ISBN: "9786041000002", Title: "Vũ trụ", Genre: catalog.Science, Copies: 1, Available: 1},
			`{"id":2,"isbn":"9786041000002","title":"Vũ trụ","genre":"science","copies":1,"available":1}`},
		{"phiếu chưa trả", toLoanJSON(loan),
			`{"id":7,"book_id":1,"member_id":2,"borrowed_at":"2026-10-08T09:30:00+07:00","due_at":"2026-10-22T00:00:00+07:00"}`},
		{"phiếu đã trả", toLoanJSON(returnedLoan),
			`{"id":7,"book_id":1,"member_id":2,"borrowed_at":"2026-10-08T09:30:00+07:00","due_at":"2026-10-22T00:00:00+07:00","returned_at":"2026-10-10T09:30:00+07:00"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.v)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%s", got)
			if string(got) != tc.want {
				t.Errorf("got  %s\nwant %s", got, tc.want)
			}
		})
	}
}

func TestGenreText(t *testing.T) {
	for g, name := range map[catalog.Genre]string{catalog.Fiction: "fiction", catalog.Science: "science", catalog.History: "history", catalog.Tech: "tech"} {
		text, err := g.MarshalText()
		if err != nil || string(text) != name {
			t.Errorf("%v.MarshalText() = %q, %v; want %q", g, text, err, name)
		}
		var back catalog.Genre
		if err := back.UnmarshalText([]byte(name)); err != nil || back != g {
			t.Errorf("UnmarshalText(%q) = %v, %v; want %v", name, back, err, g)
		}
	}
	for _, bad := range []string{"", "Tech", "TECH", "poetry", "4"} {
		g := catalog.History
		if err := g.UnmarshalText([]byte(bad)); !errors.Is(err, catalog.ErrUnknownGenre) || g != catalog.History {
			t.Errorf("UnmarshalText(%q) = %v, err %v; want ErrUnknownGenre and the genre unchanged", bad, g, err)
		}
	}
	if _, err := json.Marshal(catalog.Book{Genre: catalog.Genre(9)}); !errors.Is(err, catalog.ErrUnknownGenre) {
		t.Errorf("marshalling Genre(9) err = %v, want ErrUnknownGenre", err)
	}
	var b catalog.Book
	if err := json.Unmarshal([]byte(`{"genre":"history"}`), &b); err != nil || b.Genre != catalog.History {
		t.Errorf("unmarshal genre history = %v, %v", b.Genre, err)
	}
}
