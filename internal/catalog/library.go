package catalog

import (
	"cmp"
	"maps"
	"slices"
)

type loanKey struct{ bookID, memberID int }

type Library struct {
	books map[int]Book
	loans map[loanKey]int
}

func NewLibrary(books []Book) *Library {
	l := &Library{books: make(map[int]Book, len(books)), loans: make(map[loanKey]int)}
	for _, b := range books {
		l.books[b.ID] = b
	}
	return l
}

func (l *Library) Book(id int) (Book, bool) {
	b, ok := l.books[id]
	return b, ok
}

func (l *Library) Books() []Book {
	return slices.SortedFunc(maps.Values(l.books), func(a, b Book) int { return cmp.Compare(a.ID, b.ID) })
}

func (l *Library) activeLoans(memberID int) int {
	n := 0
	for key, count := range l.loans {
		if key.memberID == memberID {
			n += count
		}
	}
	return n
}

func (l *Library) Borrow(bookID, memberID int) error {
	b, ok := l.books[bookID]
	if !ok {
		return &LoanError{Op: "borrow", MemberID: memberID, BookID: bookID, Err: ErrNotFound}
	}
	if l.activeLoans(memberID) >= MaxLoans {
		return &LoanError{Op: "borrow", MemberID: memberID, BookID: bookID, Err: ErrLimitReached}
	}
	if !b.Borrow() {
		return &LoanError{Op: "borrow", MemberID: memberID, BookID: bookID, Err: ErrNoCopies}
	}
	l.books[bookID] = b
	l.loans[loanKey{bookID, memberID}]++
	return nil
}

func (l *Library) Return(bookID, memberID int) error {
	b, ok := l.books[bookID]
	if !ok {
		return &LoanError{Op: "return", MemberID: memberID, BookID: bookID, Err: ErrNotFound}
	}
	key := loanKey{bookID, memberID}
	if l.loans[key] == 0 {
		return &LoanError{Op: "return", MemberID: memberID, BookID: bookID, Err: ErrNotBorrowed}
	}
	b.Return()
	l.books[bookID] = b
	if l.loans[key]--; l.loans[key] == 0 {
		delete(l.loans, key)
	}
	return nil
}
