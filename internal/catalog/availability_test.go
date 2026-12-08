package catalog

import "testing"

func TestBorrow(t *testing.T) {
	avail := 1
	if ok := Borrow(&avail); !ok || avail != 0 {
		t.Fatalf("1st Borrow = %t, avail = %d; want true, 0", ok, avail)
	}
	if ok := Borrow(&avail); ok || avail != 0 {
		t.Errorf("2nd Borrow = %t, avail = %d; want false, 0", ok, avail)
	}
}

func TestBorrowRejectsNegativeAndNil(t *testing.T) {
	avail := -1
	if ok := Borrow(&avail); ok || avail != -1 {
		t.Errorf("Borrow(-1) = %t, avail = %d; want false, -1", ok, avail)
	}
	if Borrow(nil) {
		t.Error("Borrow(nil) = true, want false")
	}
}

func TestReturn(t *testing.T) {
	avail := 0
	for _, want := range []int{1, 2, 2} {
		Return(&avail, 2)
		if avail != want {
			t.Fatalf("after Return(&avail, 2): avail = %d, want %d", avail, want)
		}
	}
	Return(nil, 2)
}
