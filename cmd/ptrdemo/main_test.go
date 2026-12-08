package main

import "testing"

func TestNewCounterReturnsIndependentPointers(t *testing.T) {
	a := newCounter()
	*a++
	b := newCounter()
	if a == b || *a != 1 || *b != 0 {
		t.Errorf("newCounter: a=%p(%d) b=%p(%d); want distinct pointers with 1 and 0", a, *a, b, *b)
	}
}
