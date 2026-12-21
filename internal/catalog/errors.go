package catalog

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound      = errors.New("book not found")
	ErrNoCopies      = errors.New("no copies available")
	ErrLimitReached  = fmt.Errorf("loan limit of %d books reached", MaxLoans)
	ErrNotBorrowed   = errors.New("book not borrowed by this member")
	ErrDuplicateISBN = errors.New("duplicate ISBN")
	ErrBookOnLoan    = errors.New("book has copies on loan")
)

type LoanError struct {
	Op       string
	MemberID int
	BookID   int
	Err      error
}

func (e *LoanError) Error() string {
	return fmt.Sprintf("%s member=%d book=%d: %v", e.Op, e.MemberID, e.BookID, e.Err)
}

func (e *LoanError) Unwrap() error { return e.Err }
