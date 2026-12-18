package catalog

import "time"

type Loan struct {
	ID         int
	BookID     int
	MemberID   int
	BorrowedAt time.Time
	DueAt      time.Time
	ReturnedAt *time.Time
}

func (l Loan) IsReturned() bool { return l.ReturnedAt != nil }

func (l *Loan) MarkReturned(t time.Time) {
	if l.IsReturned() {
		return
	}
	l.ReturnedAt = &t
}

// LateDays is how many days the loan is overdue at t, or was when returned.
func (l Loan) LateDays(t time.Time) int {
	if l.IsReturned() {
		t = *l.ReturnedAt
	}
	return LateDays(l.DueAt, t)
}
