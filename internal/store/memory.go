package store

import (
	"cmp"
	"maps"
	"slices"

	"github.com/ductvh-3178/golib/internal/catalog"
)

var _ Store = (*MemoryStore)(nil)

type MemoryStore struct {
	books  map[int]catalog.Book
	nextID int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{books: make(map[int]catalog.Book)}
}

func (s *MemoryStore) Add(b catalog.Book) int {
	s.nextID++
	b.ID = s.nextID
	s.books[b.ID] = b
	return b.ID
}

func (s *MemoryStore) Get(id int) (catalog.Book, bool) {
	b, ok := s.books[id]
	return b, ok
}

func (s *MemoryStore) Update(b catalog.Book) bool {
	if _, ok := s.books[b.ID]; !ok {
		return false
	}
	s.books[b.ID] = b
	return true
}

// Delete removes the book and reports whether it was there.
func (s *MemoryStore) Delete(id int) bool {
	if _, ok := s.books[id]; !ok {
		return false
	}
	delete(s.books, id)
	return true
}

func (s *MemoryStore) List() []catalog.Book {
	return slices.SortedFunc(maps.Values(s.books), func(a, b catalog.Book) int {
		return cmp.Compare(a.ID, b.ID)
	})
}
