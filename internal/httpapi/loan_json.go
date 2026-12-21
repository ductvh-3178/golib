package httpapi

import (
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

// LoanJSON is a loan as the API sends it. An open loan has no returned_at.
type LoanJSON struct {
	ID         int        `json:"id"`
	BookID     int        `json:"book_id"`
	MemberID   int        `json:"member_id"`
	BorrowedAt time.Time  `json:"borrowed_at"`
	DueAt      time.Time  `json:"due_at"`
	ReturnedAt *time.Time `json:"returned_at,omitempty"`
}

func toLoanJSON(l catalog.Loan) LoanJSON {
	return LoanJSON{ID: l.ID, BookID: l.BookID, MemberID: l.MemberID, BorrowedAt: l.BorrowedAt, DueAt: l.DueAt, ReturnedAt: l.ReturnedAt}
}
