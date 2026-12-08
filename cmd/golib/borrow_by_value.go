package main

func BorrowByValue(available int) bool {
	if available <= 0 {
		return false
	}
	available--
	return true
}
