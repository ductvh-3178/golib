package catalog

import (
	"errors"
	"strings"
)

type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Msg }

func (b Book) Validate() error {
	var errs []error
	if !IsISBN13(b.ISBN) {
		errs = append(errs, &ValidationError{"ISBN", "must have 13 digits"})
	}
	if strings.TrimSpace(b.Title) == "" {
		errs = append(errs, &ValidationError{"Title", "is empty"})
	}
	if b.Copies < 1 {
		errs = append(errs, &ValidationError{"Copies", "must be >= 1"})
	}
	if b.Available < 0 || b.Available > b.Copies {
		errs = append(errs, &ValidationError{"Available", "must be in [0, Copies]"})
	}
	return errors.Join(errs...)
}

// IsISBN13 reports whether s is exactly 13 ASCII digits.
func IsISBN13(s string) bool {
	if len(s) != 13 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
