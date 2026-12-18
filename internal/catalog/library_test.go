package catalog

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

type mapStore map[int]Book

func (m mapStore) Get(id int) (Book, bool) {
	b, ok := m[id]
	return b, ok
}

func (m mapStore) Update(b Book) bool {
	_, ok := m[b.ID]
	if ok {
		m[b.ID] = b
	}
	return ok
}

func newTestLibrary() *Library {
	return NewLibrary(mapStore{
		1: {ID: 1, Title: "Dế Mèn phiêu lưu ký", Copies: 2, Available: 2},
		2: {ID: 2, Title: "Vũ trụ", Copies: 1, Available: 0},
		3: {ID: 3, Title: "Số Đỏ", Copies: 5, Available: 5},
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
			before, _ := l.books.Get(tc.bookID)
			err := l.Borrow(tc.bookID, tc.memberID)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Borrow(%d, %d) = %v, want errors.Is %v", tc.bookID, tc.memberID, err, tc.wantErr)
			}
			after, _ := l.books.Get(tc.bookID)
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
	if b, _ := l.books.Get(1); b.Available != 2 {
		t.Errorf("Available after return = %d, want 2", b.Available)
	}
	if err := l.Return(1, 1); !errors.Is(err, ErrNotBorrowed) {
		t.Errorf("second Return = %v, want ErrNotBorrowed", err)
	}
}

func TestBorrowAtRecordsDueDate(t *testing.T) {
	l := newTestLibrary()
	at := vnTime(2026, time.October, 8, 9, 30)
	loan, err := l.BorrowAt(1, 1, at)
	if err != nil {
		t.Fatal(err)
	}
	want := Loan{ID: 1, BookID: 1, MemberID: 1, BorrowedAt: at, DueAt: vnTime(2026, time.October, 22, 0, 0)}
	if !reflect.DeepEqual(loan, want) {
		t.Errorf("loan = %+v, want %+v", loan, want)
	}
	if second, _ := l.BorrowAt(3, 2, at); second.ID != 2 {
		t.Errorf("second loan ID = %d, want 2", second.ID)
	}
}

func TestReturnAtClosesOldestOpenLoan(t *testing.T) {
	l := newTestLibrary()
	first, _ := l.BorrowAt(3, 1, vnTime(2026, time.October, 1, 9, 0))
	second, _ := l.BorrowAt(3, 1, vnTime(2026, time.October, 5, 9, 0))
	returnedAt := vnTime(2026, time.October, 25, 8, 0)

	got, err := l.ReturnAt(3, 1, returnedAt)
	if err != nil || got.ID != first.ID || !got.ReturnedAt.Equal(returnedAt) {
		t.Fatalf("ReturnAt = %+v, %v; want loan %d returned at %v", got, err, first.ID, returnedAt)
	}
	if got.LateDays(time.Time{}) != 10 {
		t.Errorf("LateDays of returned loan = %d, want 10", got.LateDays(time.Time{}))
	}
	if got, _ = l.ReturnAt(3, 1, returnedAt); got.ID != second.ID {
		t.Errorf("second ReturnAt closed loan %d, want %d", got.ID, second.ID)
	}
	if _, err := l.ReturnAt(3, 1, returnedAt); !errors.Is(err, ErrNotBorrowed) {
		t.Errorf("third ReturnAt = %v, want ErrNotBorrowed", err)
	}
}

func TestOverdue(t *testing.T) {
	l := newTestLibrary()
	l.BorrowAt(3, 1, vnTime(2026, time.October, 1, 9, 0))
	l.BorrowAt(1, 1, vnTime(2026, time.October, 8, 9, 0))
	l.BorrowAt(3, 2, vnTime(2026, time.October, 2, 9, 0))
	l.ReturnAt(3, 2, vnTime(2026, time.October, 30, 9, 0))

	cases := []struct {
		name string
		now  time.Time
		want []int
	}{
		{"chưa phiếu nào quá hạn", vnTime(2026, time.October, 15, 23, 59), nil},
		{"đúng ngày hạn chưa tính trễ", vnTime(2026, time.October, 22, 23, 59), []int{1}},
		{"cả hai phiếu chưa trả", vnTime(2026, time.October, 23, 0, 1), []int{1, 2}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var ids []int
			for _, loan := range l.Overdue(tc.now) {
				ids = append(ids, loan.ID)
			}
			if !reflect.DeepEqual(ids, tc.want) {
				t.Errorf("Overdue IDs = %v, want %v", ids, tc.want)
			}
		})
	}
}
