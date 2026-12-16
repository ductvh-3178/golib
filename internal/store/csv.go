package store

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/ductvh-3178/golib/internal/catalog"
)

const (
	colID = iota
	colISBN
	colTitle
	colAuthor
	colYear
	colGenre
	colCopies
	colAvailable
	columnCount
)

var csvHeader = []string{"id", "isbn", "title", "author", "year", "genre", "copies", "available"}

var ErrBadHeader = errors.New("tiêu đề csv không đúng")

// ReadBooks reads a catalog CSV that starts with a header row. It returns no
// books at all if any row is malformed or fails catalog.Book.Validate.
func ReadBooks(r io.Reader) ([]catalog.Book, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = columnCount

	header, err := cr.Read()
	if err != nil && err != io.EOF {
		return nil, fmt.Errorf("đọc csv: %w", err)
	}
	if !slices.Equal(header, csvHeader) {
		return nil, fmt.Errorf("%w: cần %q", ErrBadHeader, strings.Join(csvHeader, ","))
	}

	var books []catalog.Book
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			return books, nil
		}
		if err != nil {
			return nil, fmt.Errorf("đọc csv: %w", err)
		}
		b, col, err := parseRecord(rec)
		if err != nil {
			line, _ := cr.FieldPos(col)
			return nil, fmt.Errorf("dòng %d: %w", line, err)
		}
		books = append(books, b)
	}
}

func parseRecord(rec []string) (b catalog.Book, badCol int, err error) {
	b = catalog.Book{ISBN: rec[colISBN], Title: rec[colTitle], Author: rec[colAuthor]}
	for _, f := range []struct {
		col int
		dst *int
	}{
		{colID, &b.ID}, {colYear, &b.Year}, {colCopies, &b.Copies}, {colAvailable, &b.Available},
	} {
		if *f.dst, err = strconv.Atoi(rec[f.col]); err != nil {
			return catalog.Book{}, f.col, fmt.Errorf("cột %s: %w", csvHeader[f.col], err)
		}
	}
	if b.Genre, err = catalog.ParseGenre(rec[colGenre]); err != nil {
		return catalog.Book{}, colGenre, fmt.Errorf("cột %s: %w", csvHeader[colGenre], err)
	}
	if err := b.Validate(); err != nil {
		return catalog.Book{}, colID, err
	}
	return b, 0, nil
}

func WriteBooks(w io.Writer, books []catalog.Book) error {
	cw := csv.NewWriter(w)
	if err := cw.Write(csvHeader); err != nil {
		return fmt.Errorf("ghi csv: %w", err)
	}
	for _, b := range books {
		rec := []string{
			strconv.Itoa(b.ID), b.ISBN, b.Title, b.Author, strconv.Itoa(b.Year),
			b.Genre.String(), strconv.Itoa(b.Copies), strconv.Itoa(b.Available),
		}
		if err := cw.Write(rec); err != nil {
			return fmt.Errorf("ghi csv: %w", err)
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return fmt.Errorf("ghi csv: %w", err)
	}
	return nil
}
