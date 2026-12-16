package importer

import (
	"sync"

	"github.com/ductvh-3178/golib/internal/catalog"
)

type SafeStore struct {
	mu    sync.RWMutex
	books map[string]catalog.Book
}

func NewSafeStore() *SafeStore {
	return &SafeStore{books: make(map[string]catalog.Book)}
}

func (s *SafeStore) Add(b catalog.Book) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.books[b.ISBN]; ok {
		return false
	}
	s.books[b.ISBN] = b
	return true
}

func (s *SafeStore) Get(isbn string) (catalog.Book, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.books[isbn]
	return b, ok
}

func (s *SafeStore) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.books)
}
