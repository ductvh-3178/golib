package store

import "github.com/ductvh-3178/golib/internal/catalog"

type BookReader interface {
	Get(id int) (catalog.Book, bool)
	List() []catalog.Book
}

type BookWriter interface {
	Add(b catalog.Book) int
	Update(b catalog.Book) bool
}

type Store interface {
	BookReader
	BookWriter
}

func CountAvailable(r BookReader) int {
	n := 0
	for _, b := range r.List() {
		if b.IsAvailable() {
			n++
		}
	}
	return n
}
