package catalog

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound     = errors.New("book not found")
	ErrNoCopies     = errors.New("no copies available")
	ErrLimitReached = fmt.Errorf("loan limit of %d books reached", MaxLoans)
	ErrNotBorrowed  = errors.New("book not borrowed by this member")
)
