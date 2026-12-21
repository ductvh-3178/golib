package httpapi

import (
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

// LoanJSON is a loan as the API sends it: due_at is a day, and an open loan
// has no returned_at.
type LoanJSON struct {
	ID         int        `json:"id"`
	BookID     int        `json:"book_id"`
	MemberID   int        `json:"member_id"`
	BorrowedAt time.Time  `json:"borrowed_at"`
	DueAt      Date       `json:"due_at"`
	ReturnedAt *time.Time `json:"returned_at,omitempty"`
}

// toLoanJSON writes every time in Vietnam time, like the due day.
func toLoanJSON(l catalog.Loan) LoanJSON {
	out := LoanJSON{ID: l.ID, BookID: l.BookID, MemberID: l.MemberID, BorrowedAt: l.BorrowedAt.In(catalog.VN), DueAt: Date{l.DueAt}}
	if l.ReturnedAt != nil {
		returned := l.ReturnedAt.In(catalog.VN)
		out.ReturnedAt = &returned
	}
	return out
}
