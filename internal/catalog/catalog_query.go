package catalog

import (
	"cmp"
	"slices"
)

func (c *Catalog) SortedByYear() []Book {
	sorted := slices.Clone(c.books)
	slices.SortFunc(sorted, func(a, b Book) int {
		return cmp.Or(
			cmp.Compare(b.Year, a.Year),
			cmp.Compare(a.Title, b.Title),
		)
	})
	return sorted
}

func (c *Catalog) ByAuthor(name string) []Book {
	found := []Book{}
	for _, b := range c.books {
		if b.Author == name {
			found = append(found, b)
		}
	}
	return found
}
