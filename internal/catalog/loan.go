package catalog

import "time"

type Loan struct {
	ID         int
	BookID     int
	MemberID   int
	BorrowedAt time.Time
	ReturnedAt *time.Time
}

func (l Loan) IsReturned() bool { return l.ReturnedAt != nil }

func (l *Loan) MarkReturned(t time.Time) {
	if l.IsReturned() {
		return
	}
	l.ReturnedAt = &t
}
