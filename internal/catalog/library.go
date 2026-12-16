package catalog

type loanKey struct{ bookID, memberID int }

type BookStore interface {
	Get(id int) (Book, bool)
	Update(b Book) bool
}

type Library struct {
	books BookStore
	loans map[loanKey]int
}

func NewLibrary(books BookStore) *Library {
	return &Library{books: books, loans: make(map[loanKey]int)}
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
	b, ok := l.books.Get(bookID)
	if !ok {
		return &LoanError{Op: "borrow", MemberID: memberID, BookID: bookID, Err: ErrNotFound}
	}
	if l.activeLoans(memberID) >= MaxLoans {
		return &LoanError{Op: "borrow", MemberID: memberID, BookID: bookID, Err: ErrLimitReached}
	}
	if !b.Borrow() {
		return &LoanError{Op: "borrow", MemberID: memberID, BookID: bookID, Err: ErrNoCopies}
	}
	l.books.Update(b)
	l.loans[loanKey{bookID, memberID}]++
	return nil
}

func (l *Library) Return(bookID, memberID int) error {
	b, ok := l.books.Get(bookID)
	if !ok {
		return &LoanError{Op: "return", MemberID: memberID, BookID: bookID, Err: ErrNotFound}
	}
	key := loanKey{bookID, memberID}
	if l.loans[key] == 0 {
		return &LoanError{Op: "return", MemberID: memberID, BookID: bookID, Err: ErrNotBorrowed}
	}
	b.Return()
	l.books.Update(b)
	if l.loans[key]--; l.loans[key] == 0 {
		delete(l.loans, key)
	}
	return nil
}
