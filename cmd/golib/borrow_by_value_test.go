package main

import "testing"

func TestBorrowByValueLeavesCallerUnchanged(t *testing.T) {
	avail := 1
	first := BorrowByValue(avail)
	second := BorrowByValue(avail)
	if !first || !second || avail != 1 {
		t.Errorf("BorrowByValue twice = %t, %t, avail = %d; want true, true, 1", first, second, avail)
	}
}
