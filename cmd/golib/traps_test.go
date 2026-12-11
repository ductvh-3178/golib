package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func TestValidateOKReturnsUntypedNil(t *testing.T) {
	cases := []struct {
		name      string
		book      catalog.Book
		wantNil   bool
		wantField string
	}{
		{"valid book", catalog.Book{Title: "Go"}, true, ""},
		{"empty title", catalog.Book{}, false, "Title"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateOK(tc.book)
			if (err == nil) != tc.wantNil {
				t.Fatalf("validateOK() == nil is %v, want %v (err = %#v)", err == nil, tc.wantNil, err)
			}
			if tc.wantNil {
				return
			}
			ve, ok := errors.AsType[*catalog.ValidationError](err)
			if !ok || ve.Field != tc.wantField {
				t.Errorf("validateOK() = %v, want ValidationError on %s", err, tc.wantField)
			}
		})
	}
}

func TestCodeErrorWrappedByValue(t *testing.T) {
	err := fmt.Errorf("cli: %w", fmt.Errorf("api: %w", CodeError{422}))
	var ce CodeError
	if !errors.As(err, &ce) || ce.Code != 422 {
		t.Errorf("errors.As(%v, &ce) gave ce = %+v, want Code 422", err, ce)
	}
	if !errors.Is(err, CodeError{422}) {
		t.Error("errors.Is(err, CodeError{422}) = false, want true")
	}
}

func TestTrapDemo(t *testing.T) {
	var out strings.Builder
	trapDemo(&out)
	want := "validateOK(sách hợp lệ) == nil: true\n" +
		"bọc CodeError{422}, errors.As(&ce): true 422\n"
	if got := out.String(); got != want {
		t.Errorf("trapDemo output:\n%s\nwant:\n%s", got, want)
	}
}
