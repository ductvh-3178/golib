package main

import (
	"fmt"
	"io"

	"github.com/ductvh-3178/golib/internal/catalog"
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
