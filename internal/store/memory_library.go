package store

import (
	"context"
	"sync"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

// MemoryLibrary keeps books and loans in memory and is safe for concurrent
// use. It reports a missing book as catalog.ErrNotFound and refusals with the
// other catalog errors, as a database-backed library would.
type MemoryLibrary struct {
	mu    sync.Mutex
	books *MemoryStore
	isbns map[string]bool
	loans *catalog.Library
}

// NewMemoryLibrary holds books numbered from 1 in the given order.
func NewMemoryLibrary(books ...catalog.Book) *MemoryLibrary {
	mem := NewMemoryStore()
	isbns := make(map[string]bool, len(books))
	for _, b := range books {
		mem.Add(b)
		isbns[b.ISBN] = true
	}
	return &MemoryLibrary{books: mem, isbns: isbns, loans: catalog.NewLibrary(mem)}
}

// Ping always succeeds: memory has nothing to lose touch with.
func (l *MemoryLibrary) Ping(context.Context) error { return nil }

func (l *MemoryLibrary) ListBooks(_ context.Context) ([]catalog.Book, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.books.List(), nil
}

func (l *MemoryLibrary) GetBook(_ context.Context, id int) (catalog.Book, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.books.Get(id)
	if !ok {
		return catalog.Book{}, catalog.ErrNotFound
	}
	return b, nil
}

// CreateBook stores b under the next free ID. ISBNs are unique.
func (l *MemoryLibrary) CreateBook(_ context.Context, b catalog.Book) (catalog.Book, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.isbns[b.ISBN] {
		return catalog.Book{}, catalog.ErrDuplicateISBN
	}
	b.ID = l.books.Add(b)
	l.isbns[b.ISBN] = true
	return b, nil
}

// ImportBooks adds all the books or, if any ISBN is taken or repeated in the
// batch, none of them; the error is a *catalog.IndexError naming the first
// such book.
func (l *MemoryLibrary) ImportBooks(_ context.Context, books []catalog.Book) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	batch := make(map[string]bool, len(books))
	for i, b := range books {
		if l.isbns[b.ISBN] || batch[b.ISBN] {
			return 0, &catalog.IndexError{Index: i, Err: catalog.ErrDuplicateISBN}
		}
		batch[b.ISBN] = true
	}
	for _, b := range books {
		l.books.Add(b)
		l.isbns[b.ISBN] = true
	}
	return len(books), nil
}

// DeleteBook removes a book none of whose copies is on loan.
func (l *MemoryLibrary) DeleteBook(_ context.Context, id int) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.books.Get(id)
	if !ok {
		return catalog.ErrNotFound
	}
	if b.Available < b.Copies {
		return catalog.ErrBookOnLoan
	}
	l.books.Delete(id)
	delete(l.isbns, b.ISBN)
	return nil
}

// Borrow lends one copy of the book to the member at the given time, due
// catalog.DueDate(at).
func (l *MemoryLibrary) Borrow(_ context.Context, bookID, memberID int, at time.Time) (catalog.Loan, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.loans.BorrowAt(bookID, memberID, at)
}
