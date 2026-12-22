package isbn

// Valid reports whether s is exactly 13 ASCII digits. It does not verify the check digit.
func Valid(s string) bool {
	if len(s) != 13 {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
