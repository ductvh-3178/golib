package catalog

type Genre int

const (
	Fiction Genre = iota
	Science
	History
	Tech
)

const (
	MaxLoans   = 3
	LoanDays   = 14
	FinePerDay = 5000
	MaxFine    = 100000
)
