package main

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func addBook(out io.Writer, lib *library, spec string) {
	b, err := parseNewBook(spec)
	if err != nil {
		fmt.Fprintln(out, "không thêm được sách:", err)
		return
	}
	if slices.ContainsFunc(lib.snapshot(), func(old catalog.Book) bool { return old.ISBN == b.ISBN }) {
		fmt.Fprintf(out, "không thêm được sách: ISBN %s đã có\n", b.ISBN)
		return
	}
	id := lib.books.Add(b)
	fmt.Fprintf(out, "đã thêm sách %d: %s\n", id, b.Title)
}

func parseNewBook(spec string) (catalog.Book, error) {
	f := strings.Split(spec, ";")
	if len(f) != 6 {
		return catalog.Book{}, errors.New("cách dùng: add <isbn>;<tên>;<tác giả>;<năm>;<thể loại>;<số bản>")
	}
	for i := range f {
		f[i] = strings.TrimSpace(f[i])
	}
	year, errYear := strconv.Atoi(f[3])
	genre, errGenre := catalog.ParseGenre(f[4])
	copies, errCopies := strconv.Atoi(f[5])
	if err := errors.Join(errYear, errGenre, errCopies); err != nil {
		return catalog.Book{}, err
	}
	b := catalog.Book{ISBN: f[0], Title: f[1], Author: f[2], Year: year, Genre: genre, Copies: copies, Available: copies}
	return b, b.Validate()
}
