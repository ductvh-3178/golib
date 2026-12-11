package catalog

import (
	"errors"
	"fmt"
	"testing"
)

func TestLoanErrorWrappedTwice(t *testing.T) {
	l := newTestLibrary()
	err := fmt.Errorf("cli: %w", l.Borrow(2, 7))

	if !errors.Is(err, ErrNoCopies) {
		t.Errorf("errors.Is(err, ErrNoCopies) = false for %v", err)
	}
	le, ok := errors.AsType[*LoanError](err)
	if !ok {
		t.Fatalf("errors.AsType[*LoanError] found nothing in %v", err)
	}
	if le.Op != "borrow" || le.BookID != 2 || le.MemberID != 7 {
		t.Errorf("LoanError = %+v, want Op borrow, BookID 2, MemberID 7", le)
	}
	if want := "cli: borrow member=7 book=2: no copies available"; err.Error() != want {
		t.Errorf("err = %q, want %q", err, want)
	}
}

func TestLoanErrorPerOperation(t *testing.T) {
	l := newTestLibrary()
	cases := []struct {
		name    string
		do      func() error
		op      string
		bookID  int
		wantErr error
	}{
		{"borrow missing book", func() error { return l.Borrow(99, 1) }, "borrow", 99, ErrNotFound},
		{"return missing book", func() error { return l.Return(98, 1) }, "return", 98, ErrNotFound},
		{"return without loan", func() error { return l.Return(1, 1) }, "return", 1, ErrNotBorrowed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.do()
			le, ok := errors.AsType[*LoanError](err)
			if !ok || le.Op != tc.op || le.BookID != tc.bookID || !errors.Is(err, tc.wantErr) {
				t.Errorf("err = %#v, want LoanError op=%s book=%d wrapping %v", err, tc.op, tc.bookID, tc.wantErr)
			}
		})
	}
}

func TestSuccessfulLoanReturnsUntypedNil(t *testing.T) {
	l := newTestLibrary()
	if err := l.Borrow(1, 1); err != nil {
		t.Fatalf("Borrow = %#v, want nil", err)
	}
	if err := l.Return(1, 1); err != nil {
		t.Fatalf("Return = %#v, want nil", err)
	}
}
