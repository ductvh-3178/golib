package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func validateOK(b catalog.Book) error {
	if b.Title == "" {
		return &catalog.ValidationError{Field: "Title", Msg: "is empty"}
	}
	return nil
}

type CodeError struct{ Code int }

func (e CodeError) Error() string { return fmt.Sprintf("code %d", e.Code) }

func trapDemo(out io.Writer) {
	valid := catalog.Book{ISBN: "9786041000005", Title: "Go", Copies: 1, Available: 1}
	fmt.Fprintln(out, "validateOK(sách hợp lệ) == nil:", validateOK(valid) == nil)

	var ce CodeError
	ok := errors.As(fmt.Errorf("api: %w", CodeError{422}), &ce)
	fmt.Fprintln(out, "bọc CodeError{422}, errors.As(&ce):", ok, ce.Code)
}
