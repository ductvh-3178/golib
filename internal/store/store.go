package store

import (
	"cmp"
	"maps"
	"slices"

	"github.com/ductvh-3178/golib/internal/catalog"
)

type Store interface {
	Add(b catalog.Book) int
	Get(id int) (catalog.Book, bool)
	Update(b catalog.Book) bool
	List() []catalog.Book
}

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

func (s *MemoryStore) List() []catalog.Book {
	return slices.SortedFunc(maps.Values(s.books), func(a, b catalog.Book) int {
		return cmp.Compare(a.ID, b.ID)
	})
}

func CountAvailable(s Store) int {
	n := 0
	for _, b := range s.List() {
		if b.IsAvailable() {
			n++
		}
	}
	return n
}
