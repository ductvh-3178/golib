package store

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func TestMemoryLibraryBooks(t *testing.T) {
	ctx := t.Context()
	l := NewMemoryLibrary(catalog.Book{ISBN: "9780000000001", Title: "A", Copies: 1, Available: 1})

	if _, err := l.GetBook(ctx, 2); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("GetBook(2) err = %v, want ErrNotFound", err)
	}
	b, err := l.CreateBook(ctx, catalog.Book{ID: 99, ISBN: "9780000000002", Title: "B", Copies: 1, Available: 1})
	if err != nil || b.ID != 2 {
		t.Fatalf("CreateBook = %+v, %v; want ID 2 whatever ID was given", b, err)
	}
	if got, err := l.GetBook(ctx, 2); err != nil || got != b {
		t.Errorf("GetBook(2) = %+v, %v; want %+v", got, err, b)
	}
	if _, err := l.CreateBook(ctx, catalog.Book{ISBN: "9780000000001"}); !errors.Is(err, catalog.ErrDuplicateISBN) {
		t.Errorf("CreateBook with a taken ISBN err = %v, want ErrDuplicateISBN", err)
	}
	if books, _ := l.ListBooks(ctx); len(books) != 2 || books[0].Title != "A" || books[1].Title != "B" {
		t.Errorf("ListBooks = %+v", books)
	}
}

func TestMemoryLibraryBorrow(t *testing.T) {
	ctx := t.Context()
	at := time.Date(2026, 12, 21, 9, 0, 0, 0, catalog.VN)
	l := NewMemoryLibrary(catalog.Book{Title: "A", Copies: 1, Available: 1})

	loan, err := l.Borrow(ctx, 1, 5, at)
	if err != nil || loan.BookID != 1 || loan.MemberID != 5 || !loan.BorrowedAt.Equal(at) || !loan.DueAt.Equal(catalog.DueDate(at)) {
		t.Fatalf("Borrow = %+v, %v", loan, err)
	}
	if b, _ := l.GetBook(ctx, 1); b.Available != 0 {
		t.Errorf("available = %d after the loan, want 0", b.Available)
	}
	if _, err := l.Borrow(ctx, 1, 6, at); !errors.Is(err, catalog.ErrNoCopies) {
		t.Errorf("borrow of a book with no copy left err = %v, want ErrNoCopies", err)
	}
	if _, err := l.Borrow(ctx, 9, 5, at); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("borrow of a missing book err = %v, want ErrNotFound", err)
	}
}

func TestMemoryLibraryConcurrentBorrowLendsEachCopyOnce(t *testing.T) {
	const copies, members = 5, 40
	l := NewMemoryLibrary(catalog.Book{Title: "A", Copies: copies, Available: copies})
	var lent atomic.Int32
	var wg sync.WaitGroup
	for m := 1; m <= members; m++ {
		wg.Go(func() {
			if _, err := l.Borrow(t.Context(), 1, m, time.Now()); err == nil {
				lent.Add(1)
			} else if !errors.Is(err, catalog.ErrNoCopies) {
				t.Errorf("member %d: %v", m, err)
			}
		})
	}
	wg.Wait()
	if b, _ := l.GetBook(t.Context(), 1); lent.Load() != copies || b.Available != 0 {
		t.Errorf("lent %d copies, %d left; want %d lent, 0 left", lent.Load(), b.Available, copies)
	}
}

func TestMemoryLibraryDeleteBook(t *testing.T) {
	ctx := t.Context()
	l := NewMemoryLibrary(
		catalog.Book{Title: "A", Copies: 1, Available: 1},
		catalog.Book{Title: "B", Copies: 2, Available: 2},
	)
	if _, err := l.Borrow(ctx, 2, 1, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := l.DeleteBook(ctx, 2); !errors.Is(err, catalog.ErrBookOnLoan) {
		t.Errorf("delete of a book on loan err = %v, want ErrBookOnLoan", err)
	}
	if err := l.DeleteBook(ctx, 1); err != nil {
		t.Errorf("DeleteBook(1) = %v", err)
	}
	if _, err := l.GetBook(ctx, 1); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("deleted book still there: %v", err)
	}
	if err := l.DeleteBook(ctx, 1); !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("second delete err = %v, want ErrNotFound", err)
	}
	if b, err := l.CreateBook(ctx, catalog.Book{ISBN: "9780000000009"}); err != nil || b.ID != 3 {
		t.Errorf("CreateBook after a delete = %+v, %v; want ID 3, never reusing 1", b, err)
	}
}

func TestMemoryLibraryImportBooks(t *testing.T) {
	ctx := t.Context()
	l := NewMemoryLibrary(catalog.Book{ISBN: "9780000000001", Title: "A", Copies: 1, Available: 1})
	batch := []catalog.Book{{ISBN: "9780000000002"}, {ISBN: "9780000000003"}}

	var idx *catalog.IndexError
	if _, err := l.ImportBooks(ctx, append(batch, catalog.Book{ISBN: "9780000000001"})); !errors.As(err, &idx) || idx.Index != 2 || !errors.Is(err, catalog.ErrDuplicateISBN) {
		t.Errorf("import with a taken ISBN err = %v, want IndexError{2, ErrDuplicateISBN}", err)
	}
	if _, err := l.ImportBooks(ctx, append(batch, batch[0])); !errors.As(err, &idx) || idx.Index != 2 {
		t.Errorf("import repeating an ISBN err = %v, want IndexError at 2", err)
	}
	if books, _ := l.ListBooks(ctx); len(books) != 1 {
		t.Fatalf("a refused import left %d books, want 1", len(books))
	}
	if n, err := l.ImportBooks(ctx, batch); n != 2 || err != nil {
		t.Fatalf("ImportBooks = %d, %v", n, err)
	}
	if b, err := l.GetBook(ctx, 3); err != nil || b.ISBN != "9780000000003" {
		t.Errorf("GetBook(3) = %+v, %v", b, err)
	}
	if _, err := l.CreateBook(ctx, catalog.Book{ISBN: "9780000000002"}); !errors.Is(err, catalog.ErrDuplicateISBN) {
		t.Errorf("CreateBook with an imported ISBN err = %v, want ErrDuplicateISBN", err)
	}
	if err := l.DeleteBook(ctx, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := l.CreateBook(ctx, catalog.Book{ISBN: "9780000000002"}); err != nil {
		t.Errorf("CreateBook after deleting that ISBN = %v, want it free again", err)
	}
}
