package store

import "github.com/ductvh-3178/golib/internal/catalog"

// Merge adds books to s. A book whose ISBN is already present only adds its
// Copies and Available to the existing entry.
func Merge(s Store, books []catalog.Book) {
	idByISBN := make(map[string]int)
	for _, b := range s.List() {
		idByISBN[b.ISBN] = b.ID
	}
	for _, b := range books {
		id, ok := idByISBN[b.ISBN]
		if !ok {
			idByISBN[b.ISBN] = s.Add(b)
			continue
		}
		old, _ := s.Get(id)
		old.Copies += b.Copies
		old.Available += b.Available
		s.Update(old)
	}
}
