package store

import (
	"fmt"
	"os"
	"sync"

	"github.com/ductvh-3178/golib/internal/catalog"
)

var _ Store = (*SharedStore)(nil)

// SharedStore is a MemoryStore safe for concurrent use whose whole catalog
// can be swapped at once, as when an HTTP server reloads the file.
type SharedStore struct {
	mu       sync.RWMutex
	mem      *MemoryStore
	reloadMu sync.Mutex
}

func NewSharedStore(books []catalog.Book) *SharedStore {
	s := &SharedStore{}
	s.Replace(books)
	return s
}

// Replace swaps in books, numbered from 1 in order, in one step: readers see
// either the old catalog or the new one, never a mix.
func (s *SharedStore) Replace(books []catalog.Book) {
	mem := NewMemoryStore()
	for _, b := range books {
		mem.Add(b)
	}
	s.mu.Lock()
	s.mem = mem
	s.mu.Unlock()
}

// ReloadFrom replaces the catalog with the CSV at path. Unlike LoadFile, a
// missing file is an error: on any error the current catalog is kept.
// Reloads run one at a time so a slow one cannot overwrite a newer one.
func (s *SharedStore) ReloadFrom(path string) (int, error) {
	s.reloadMu.Lock()
	defer s.reloadMu.Unlock()
	f, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("nạp lại catalog: %w", err)
	}
	defer f.Close()
	books, err := ReadBooks(f)
	if err != nil {
		return 0, fmt.Errorf("nạp lại %s: %w", path, err)
	}
	s.Replace(books)
	return len(books), nil
}

func (s *SharedStore) Add(b catalog.Book) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.mem.Add(b)
}

func (s *SharedStore) Get(id int) (catalog.Book, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.mem.Get(id)
}

func (s *SharedStore) Update(b catalog.Book) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.mem.Update(b)
}

func (s *SharedStore) List() []catalog.Book {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.mem.List()
}
