package catalog

import (
	"errors"
	"slices"
	"testing"
)

func validBook() Book {
	return Book{ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Copies: 2, Available: 2}
}

func fieldsOf(err error) []string {
	var fields []string
	for _, e := range err.(interface{ Unwrap() []error }).Unwrap() {
		if ve, ok := errors.AsType[*ValidationError](e); ok {
			fields = append(fields, ve.Field)
		}
	}
	return fields
}

func TestValidate(t *testing.T) {
	cases := []struct {
		name       string
		edit       func(b *Book)
		wantFields []string
	}{
		{"short ISBN", func(b *Book) { b.ISBN = "978604100000" }, []string{"ISBN"}},
		{"long ISBN", func(b *Book) { b.ISBN = "97860410000011" }, []string{"ISBN"}},
		{"ISBN with letters", func(b *Book) { b.ISBN = "978604100000X" }, []string{"ISBN"}},
		{"blank title", func(b *Book) { b.Title = "   " }, []string{"Title"}},
		{"zero copies", func(b *Book) { b.Copies, b.Available = 0, 0 }, []string{"Copies"}},
		{"negative available", func(b *Book) { b.Available = -1 }, []string{"Available"}},
		{"available above copies", func(b *Book) { b.Available = 3 }, []string{"Available"}},
		{"three fields at once", func(b *Book) { b.ISBN, b.Title, b.Available = "123", "", 5 }, []string{"ISBN", "Title", "Available"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := validBook()
			tc.edit(&b)
			err := b.Validate()
			if err == nil {
				t.Fatal("Validate() = nil, want error")
			}
			if got := fieldsOf(err); !slices.Equal(got, tc.wantFields) {
				t.Errorf("invalid fields = %v, want %v", got, tc.wantFields)
			}
		})
	}
}

func TestValidateBoundaries(t *testing.T) {
	for _, b := range []Book{validBook(), {ISBN: "0000000000000", Title: "A", Copies: 1, Available: 0}} {
		if err := b.Validate(); err != nil {
			t.Errorf("Validate(%+v) = %v, want nil", b, err)
		}
	}
}

func TestValidateErrorText(t *testing.T) {
	err := Book{ISBN: "123", Copies: 2, Available: 5}.Validate()
	want := "ISBN: must have 13 digits\nTitle: is empty\nAvailable: must be in [0, Copies]"
	if err == nil || err.Error() != want {
		t.Errorf("Validate() error text = %q, want %q", err, want)
	}
	first, ok := errors.AsType[*ValidationError](err)
	if !ok || first.Field != "ISBN" {
		t.Errorf("AsType first = %v, %v; want ISBN", first, ok)
	}
}
