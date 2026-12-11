package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/ductvh-3178/golib/internal/catalog"
	"github.com/ductvh-3178/golib/internal/shelf"
)

func methodDemo(out io.Writer) {
	b := catalog.Book{ID: 1, Title: "Go", Year: 2023, Genre: catalog.Tech, Copies: 2, Available: 2}
	for range 3 {
		fmt.Fprintln(out, b.Borrow())
	}
	fmt.Fprintln(out, b)
	fmt.Fprintln(out, catalog.Genre(9))
}

func typeDemo(out io.Writer) {
	eb := catalog.EBook{
		Book:       catalog.Book{ID: 2, Title: "Học Go", Year: 2024, Genre: catalog.Tech, Copies: 3, Available: 3},
		FileSizeMB: 12,
	}
	for _, v := range []any{42, "Go", catalog.Tech, 3.14, nil, eb} {
		fmt.Fprintln(out, catalog.Describe(v))
	}
	before := eb.Available
	eb.Borrow()
	fmt.Fprintf(out, "eb.Available: %d -> %d\n", before, eb.Available)
}

func shelfDemo(out io.Writer) {
	s := shelf.Shelf{
		{ID: 1, Title: "Go", Year: 2015, Genre: catalog.Tech, Copies: 2, Available: 1},
		{ID: 2, Title: "Dế Mèn phiêu lưu ký", Year: 1941, Genre: catalog.Fiction, Copies: 1, Available: 1},
		{ID: 3, Title: "C", Year: 1978, Genre: catalog.Tech, Copies: 1, Available: 0},
		{ID: 4, Title: "Rust", Year: 2018, Genre: catalog.Tech, Copies: 3, Available: 3},
	}
	tech := s.Filter(func(b catalog.Book) bool { return b.Genre == catalog.Tech && b.IsAvailable() })
	fmt.Fprintln(out, tech.Map(func(b catalog.Book) string { return b.Title }))
	fmt.Fprintln(out, tech.Map(func(b catalog.Book) int { return b.Year }))
}

func validateDemo(out io.Writer) {
	bad := catalog.Book{ISBN: "123", Title: "", Copies: 2, Available: 5}
	err := bad.Validate()
	fmt.Fprintln(out, err)
	if ve, ok := errors.AsType[*catalog.ValidationError](err); ok {
		fmt.Fprintln(out, "trường lỗi đầu tiên:", ve.Field)
	}
	good := catalog.Book{ISBN: "9786041000005", Title: "Go", Copies: 2, Available: 2}
	fmt.Fprintln(out, "Validate() == nil:", good.Validate() == nil)
}

func importDemo(out io.Writer) {
	lines := []string{"9786041234567;Go", "bad-line", "9786049876543;Rust"}
	books, errs := catalog.ImportLines(lines)
	fmt.Fprintf(out, "nhập %d/%d dòng, %d lỗi\n", len(books), len(lines), len(errs))
	for _, err := range errs {
		fmt.Fprintln(out, "lỗi:", err)
	}
}
