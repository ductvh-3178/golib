package catalog

import (
	"errors"
	"testing"
)

func newTestLibrary() *Library {
	return NewLibrary([]Book{
		{ID: 1, Title: "Dế Mèn phiêu lưu ký", Copies: 2, Available: 2},
		{ID: 2, Title: "Vũ trụ", Copies: 1, Available: 0},
		{ID: 3, Title: "Số Đỏ", Copies: 5, Available: 5},
	})
}

func TestBorrowErrors(t *testing.T) {
	cases := []struct {
		name     string
		setup    func(l *Library)
		bookID   int
		memberID int
		wantErr  error
	}{
		{"không có sách", nil, 99, 1, ErrNotFound},
		{"hết bản", nil, 2, 1, ErrNoCopies},
		{"quá giới hạn", func(l *Library) {
			for range MaxLoans {
				if err := l.Borrow(3, 1); err != nil {
					t.Fatalf("setup Borrow: %v", err)
				}
			}
		}, 1, 1, ErrLimitReached},
		{"hợp lệ", nil, 1, 1, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := newTestLibrary()
			if tc.setup != nil {
				tc.setup(l)
			}
			before, _ := l.Book(tc.bookID)
			err := l.Borrow(tc.bookID, tc.memberID)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Borrow(%d, %d) = %v, want errors.Is %v", tc.bookID, tc.memberID, err, tc.wantErr)
			}
			after, _ := l.Book(tc.bookID)
			wantAvail := before.Available
			if tc.wantErr == nil {
				wantAvail--
			}
			if after.Available != wantAvail {
				t.Errorf("Available = %d, want %d", after.Available, wantAvail)
			}
		})
	}
}

func TestLimitIsPerMember(t *testing.T) {
	l := newTestLibrary()
	for range MaxLoans {
		if err := l.Borrow(3, 1); err != nil {
			t.Fatal(err)
		}
	}
	if err := l.Borrow(3, 2); err != nil {
		t.Errorf("member 2 Borrow = %v, want nil", err)
	}
	if err := l.Return(3, 1); err != nil {
		t.Fatalf("Return = %v", err)
	}
	if err := l.Borrow(1, 1); err != nil {
		t.Errorf("Borrow after returning one = %v, want nil", err)
	}
}

func TestReturnErrors(t *testing.T) {
	l := newTestLibrary()
	if err := l.Return(99, 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("Return unknown book = %v, want ErrNotFound", err)
	}
	if err := l.Return(1, 1); !errors.Is(err, ErrNotBorrowed) {
		t.Errorf("Return without loan = %v, want ErrNotBorrowed", err)
	}
	if err := l.Borrow(1, 1); err != nil {
		t.Fatal(err)
	}
	if err := l.Return(1, 2); !errors.Is(err, ErrNotBorrowed) {
		t.Errorf("Return by another member = %v, want ErrNotBorrowed", err)
	}
	if err := l.Return(1, 1); err != nil {
		t.Errorf("Return own loan = %v, want nil", err)
	}
	if b, _ := l.Book(1); b.Available != 2 {
		t.Errorf("Available after return = %d, want 2", b.Available)
	}
	if err := l.Return(1, 1); !errors.Is(err, ErrNotBorrowed) {
		t.Errorf("second Return = %v, want ErrNotBorrowed", err)
	}
}

func TestLibraryBooksSortedByID(t *testing.T) {
	l := NewLibrary([]Book{{ID: 3}, {ID: 1}, {ID: 2}})
	var ids []int
	for _, b := range l.Books() {
		ids = append(ids, b.ID)
	}
	if len(ids) != 3 || ids[0] != 1 || ids[1] != 2 || ids[2] != 3 {
		t.Errorf("Books IDs = %v, want [1 2 3]", ids)
	}
}
