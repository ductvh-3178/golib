package catalog

type FeeRule func(daysLate int) int

func PerDay(rate, limit int) FeeRule {
	return func(daysLate int) int {
		if daysLate <= 0 || rate <= 0 || limit <= 0 {
			return 0
		}
		if daysLate > limit/rate {
			return limit
		}
		return daysLate * rate
	}
}

func apply(rule FeeRule, days ...int) int {
	total := 0
	for _, d := range days {
		total += rule(d)
	}
	return total
}
