package shelf

import "github.com/ductvh-3178/golib/internal/catalog"

type Shelf []catalog.Book

func (s Shelf) Map[T any](f func(catalog.Book) T) []T {
	out := make([]T, 0, len(s))
	for _, b := range s {
		out = append(out, f(b))
	}
	return out
}

func (s Shelf) Filter(keep func(catalog.Book) bool) Shelf {
	out := make(Shelf, 0, len(s))
	for _, b := range s {
		if keep(b) {
			out = append(out, b)
		}
	}
	return out
}
