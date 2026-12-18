package catalog

import "time"

// VN is the library's calendar. Vietnam has kept UTC+7 without daylight
// saving since 1975, so the fixed zone is exact when tzdata is missing.
var VN = loadVN()

func loadVN() *time.Location {
	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		return time.FixedZone("ICT", 7*60*60)
	}
	return loc
}

// DueDate returns midnight in VN of the day the loan falls due: LoanDays
// calendar days after the day it was borrowed.
func DueDate(borrowedAt time.Time) time.Time {
	y, m, d := borrowedAt.In(VN).Date()
	return time.Date(y, m, d+LoanDays, 0, 0, 0, 0, VN)
}

// LateDays counts the VN calendar days from the due date to returnedAt; a
// return any time on the due date itself is on time.
func LateDays(due, returnedAt time.Time) int {
	days := int(civilDay(returnedAt).Sub(civilDay(due)) / (24 * time.Hour))
	return max(days, 0)
}

// LateFeeAt is the fee owed for a loan due on due and returned at returnedAt.
func LateFeeAt(due, returnedAt time.Time) int {
	return LateFee(LateDays(due, returnedAt))
}

func civilDay(t time.Time) time.Time {
	y, m, d := t.In(VN).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
