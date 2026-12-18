package catalog

import "time"

type BookStore interface {
	Get(id int) (Book, bool)
	Update(b Book) bool
}

type Library struct {
	books BookStore
	loans []Loan
}

func NewLibrary(books BookStore) *Library {
	return &Library{books: books}
}

func (l *Library) activeLoans(memberID int) int {
	n := 0
	for _, loan := range l.loans {
		if loan.MemberID == memberID && !loan.IsReturned() {
			n++
		}
	}
	return n
}

func (l *Library) Borrow(bookID, memberID int) error {
	_, err := l.BorrowAt(bookID, memberID, time.Now())
	return err
}

func (l *Library) Return(bookID, memberID int) error {
	_, err := l.ReturnAt(bookID, memberID, time.Now())
	return err
}

// BorrowAt opens a loan made at the given time, due DueDate(at).
func (l *Library) BorrowAt(bookID, memberID int, at time.Time) (Loan, error) {
	b, ok := l.books.Get(bookID)
	if !ok {
		return Loan{}, &LoanError{Op: "borrow", MemberID: memberID, BookID: bookID, Err: ErrNotFound}
	}
	if l.activeLoans(memberID) >= MaxLoans {
		return Loan{}, &LoanError{Op: "borrow", MemberID: memberID, BookID: bookID, Err: ErrLimitReached}
	}
	if !b.Borrow() {
		return Loan{}, &LoanError{Op: "borrow", MemberID: memberID, BookID: bookID, Err: ErrNoCopies}
	}
	l.books.Update(b)
	loan := Loan{ID: len(l.loans) + 1, BookID: bookID, MemberID: memberID, BorrowedAt: at, DueAt: DueDate(at)}
	l.loans = append(l.loans, loan)
	return loan, nil
}

// ReturnAt closes the member's oldest open loan of the book at the given time.
func (l *Library) ReturnAt(bookID, memberID int, at time.Time) (Loan, error) {
	b, ok := l.books.Get(bookID)
	if !ok {
		return Loan{}, &LoanError{Op: "return", MemberID: memberID, BookID: bookID, Err: ErrNotFound}
	}
	for i := range l.loans {
		loan := &l.loans[i]
		if loan.BookID != bookID || loan.MemberID != memberID || loan.IsReturned() {
			continue
		}
		b.Return()
		l.books.Update(b)
		loan.MarkReturned(at)
		return *loan, nil
	}
	return Loan{}, &LoanError{Op: "return", MemberID: memberID, BookID: bookID, Err: ErrNotBorrowed}
}

// OpenLoans lists the loans not yet returned, oldest first.
func (l *Library) OpenLoans() []Loan {
	var open []Loan
	for _, loan := range l.loans {
		if !loan.IsReturned() {
			open = append(open, loan)
		}
	}
	return open
}

// Overdue lists the open loans that are past due at now, oldest first.
func (l *Library) Overdue(now time.Time) []Loan {
	var late []Loan
	for _, loan := range l.OpenLoans() {
		if loan.LateDays(now) > 0 {
			late = append(late, loan)
		}
	}
	return late
}
