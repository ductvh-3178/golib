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
	loans *catalog.Library
	now   func() time.Time
}

// NewMemoryLibrary holds books numbered from 1 in the given order.
func NewMemoryLibrary(books ...catalog.Book) *MemoryLibrary {
	mem := NewMemoryStore()
	for _, b := range books {
		mem.Add(b)
	}
	return &MemoryLibrary{books: mem, loans: catalog.NewLibrary(mem), now: time.Now}
}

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
	for _, have := range l.books.List() {
		if have.ISBN == b.ISBN {
			return catalog.Book{}, catalog.ErrDuplicateISBN
		}
	}
	b.ID = l.books.Add(b)
	return b, nil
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
	return nil
}

// Borrow lends one copy of the book to the member, due 14 days from now.
func (l *MemoryLibrary) Borrow(_ context.Context, bookID, memberID int) (catalog.Loan, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.loans.BorrowAt(bookID, memberID, l.now())
}
