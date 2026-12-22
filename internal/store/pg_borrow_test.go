package store

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func addBooks(t *testing.T, s *PGStore, n, copies int) {
	t.Helper()
	for i := range n {
		b := catalog.Book{ISBN: fmt.Sprintf("978%010d", i), Copies: copies, Available: copies}
		if _, err := s.CreateBook(t.Context(), b); err != nil {
			t.Fatal(err)
		}
	}
}

func available(t *testing.T, s *PGStore, id int) int {
	t.Helper()
	b, err := s.GetBook(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return b.Available
}

func TestPGStoreBorrow(t *testing.T) {
	s, ctx := NewPGStore(testDB(t)), t.Context()
	addBooks(t, s, 4, 1)
	at := time.Date(2026, 12, 22, 9, 0, 0, 123456789, catalog.VN)

	loan, err := s.Borrow(ctx, 1, 1, at)
	if err != nil {
		t.Fatal(err)
	}
	var got catalog.Loan
	err = s.db.QueryRowContext(ctx, `SELECT id, book_id, member_id, borrowed_at, due_at, returned_at FROM loans`).
		Scan(&got.ID, &got.BookID, &got.MemberID, &got.BorrowedAt, &got.DueAt, &got.ReturnedAt)
	if err != nil || got.ID != loan.ID || got.BookID != 1 || got.MemberID != 1 || !got.BorrowedAt.Equal(loan.BorrowedAt) ||
		!got.DueAt.Equal(catalog.DueDate(at)) || !loan.DueAt.Equal(got.DueAt) || got.ReturnedAt != nil {
		t.Errorf("stored %+v, %v; returned %+v", got, err, loan)
	}
	if n := available(t, s, 1); n != 0 {
		t.Errorf("available = %d after the loan, want 0", n)
	}

	refused := func(name string, book, member int, want error) {
		t.Helper()
		before := countLoans(t, s)
		if _, err := s.Borrow(ctx, book, member, at); !errors.Is(err, want) {
			t.Errorf("%s: err = %v, want %v", name, err, want)
		}
		if after := countLoans(t, s); after != before {
			t.Errorf("%s: loans went from %d to %d", name, before, after)
		}
	}
	refused("no copies", 1, 2, catalog.ErrNoCopies)
	refused("missing book", 99, 2, catalog.ErrNotFound)
	refused("missing member", 2, 99, catalog.ErrMemberNotFound)

	for _, id := range []int{2, 3} {
		if _, err := s.Borrow(ctx, id, 1, at); err != nil {
			t.Fatal(err)
		}
	}
	refused("4th loan", 4, 1, catalog.ErrLimitReached)
	if n := available(t, s, 4); n != 1 {
		t.Errorf("refused loan took a copy: available %d, want 1", n)
	}
	mustExec(t, s.db, `UPDATE loans SET returned_at = now() WHERE book_id = 2`)
	if _, err := s.Borrow(ctx, 4, 1, at); err != nil {
		t.Errorf("loan after a return = %v, want returned loans not counted", err)
	}
}

func TestPGStoreBorrowRollsBackWhenInsertFails(t *testing.T) {
	s := NewPGStore(emptySchemaDB(t))
	if err := Migrate(t.Context(), s.db); err != nil {
		t.Fatal(err)
	}
	mustExec(t, s.db, `INSERT INTO members (name, email) VALUES ('Alice', 'alice@example.com')`)
	addBooks(t, s, 1, 1)
	mustExec(t, s.db, `ALTER TABLE loans ADD CHECK (id < 0)`)
	if _, err := s.Borrow(t.Context(), 1, 1, time.Now()); !hasCode(err, "23514") {
		t.Fatalf("err = %v, want the check violation", err)
	}
	if n := available(t, s, 1); n != 1 {
		t.Errorf("available = %d after the failed loan, want 1", n)
	}
}

// borrowAll runs n Borrow calls at once and returns how many succeeded; the
// others must fail with refusal.
func borrowAll(t *testing.T, s *PGStore, n int, refusal error, pick func(i int) (book, member int)) int {
	t.Helper()
	var lent atomic.Int32
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range n {
		wg.Go(func() {
			book, member := pick(i)
			<-start
			if _, err := s.Borrow(t.Context(), book, member, time.Now()); err == nil {
				lent.Add(1)
			} else if !errors.Is(err, refusal) {
				t.Errorf("book %d member %d: %v", book, member, err)
			}
		})
	}
	close(start)
	wg.Wait()
	return int(lent.Load())
}

func TestConcurrentBorrow(t *testing.T) {
	const members, copies = 10, 3
	s := NewPGStore(testDB(t))
	addBooks(t, s, 1, copies)
	mustExec(t, s.db, `INSERT INTO members (name, email) SELECT 'm', 'm' || n FROM generate_series(3, 10) n`)
	lent := borrowAll(t, s, members, catalog.ErrNoCopies, func(i int) (int, int) { return 1, i + 1 })
	if rows, left := countLoans(t, s), available(t, s, 1); lent != copies || rows != copies || left != 0 {
		t.Errorf("số phiếu thành công = %d, loans = %d, available = %d; want 3, 3, 0", lent, rows, left)
	}
}

func TestConcurrentSameMember(t *testing.T) {
	const books = 6
	s := NewPGStore(testDB(t))
	addBooks(t, s, books, 1)
	lent := borrowAll(t, s, books, catalog.ErrLimitReached, func(i int) (int, int) { return i + 1, 1 })
	left := 0
	for id := 1; id <= books; id++ {
		left += available(t, s, id)
	}
	if rows := countLoans(t, s); lent != catalog.MaxLoans || rows != lent || left != books-lent {
		t.Errorf("số phiếu thành công = %d, loans = %d, available = %d; want 3, 3, 3", lent, rows, left)
	}
}
