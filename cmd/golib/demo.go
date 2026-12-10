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
