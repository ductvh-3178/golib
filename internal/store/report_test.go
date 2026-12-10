package store

import (
	"testing"

	"github.com/ductvh-3178/golib/internal/catalog"
)

type fakeReader struct {
	books []catalog.Book
}

func (f fakeReader) Get(id int) (catalog.Book, bool) {
	for _, b := range f.books {
		if b.ID == id {
			return b, true
		}
	}
	return catalog.Book{}, false
}

func (f fakeReader) List() []catalog.Book { return f.books }

func TestReport(t *testing.T) {
	cases := []struct {
		name   string
		reader BookReader
		want   string
	}{
		{"empty", fakeReader{}, "tổng: 0 đầu sách, 0 còn trên kệ\n"},
		{
			"one on shelf one out",
			fakeReader{books: []catalog.Book{
				{ID: 1, Title: "Go", Year: 2015, Genre: catalog.Tech, Copies: 2, Available: 1},
				{ID: 2, Title: "Số Đỏ", Year: 1936, Genre: catalog.Fiction, Copies: 1, Available: 0},
			}},
			"#1 Go (2015) [Tech] 1/2\n" +
				"#2 Số Đỏ (1936) [Fiction] 0/1\n" +
				"tổng: 2 đầu sách, 1 còn trên kệ\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Report(tc.reader); got != tc.want {
				t.Errorf("Report:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}
