package catalog

func LateFee(daysLate int) int {
	switch {
	case daysLate <= 0:
		return 0
	case daysLate > MaxFine/FinePerDay:
		return MaxFine
	default:
		return daysLate * FinePerDay
	}
}

func TotalLateFee(days ...int) int {
	total := 0
	for _, d := range days {
		if d <= 0 {
			continue
		}
		total += LateFee(d)
	}
	return total
}

func FeeInfo(days int) (fee int, capped bool) {
	return LateFee(days), days > MaxFine/FinePerDay
}

func TotalFine(fees ...int) int {
	total := 0
	for _, f := range fees {
		total += f
	}
	return total
}
