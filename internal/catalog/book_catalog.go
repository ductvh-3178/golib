package catalog

import (
	"errors"
	"fmt"
	"slices"
)

var ErrDuplicate = errors.New("catalog: duplicate ISBN")

type Catalog struct {
	books  []Book
	byISBN map[string]int
}

func NewCatalog() *Catalog {
	return &Catalog{byISBN: make(map[string]int)}
}

func (c *Catalog) Len() int { return len(c.books) }

func (c *Catalog) Add(b Book) error {
	if _, exists := c.byISBN[b.ISBN]; exists {
		return fmt.Errorf("add %s: %w", b.ISBN, ErrDuplicate)
	}
	c.byISBN[b.ISBN] = len(c.books)
	c.books = append(c.books, b)
	return nil
}

func (c *Catalog) Find(isbn string) (Book, bool) {
	i, ok := c.byISBN[isbn]
	if !ok {
		return Book{}, false
	}
	return c.books[i], true
}

func (c *Catalog) Remove(isbn string) bool {
	i := slices.IndexFunc(c.books, func(b Book) bool { return b.ISBN == isbn })
	if i < 0 {
		return false
	}
	c.books = slices.Delete(c.books, i, i+1)
	c.reindex()
	return true
}

func (c *Catalog) reindex() {
	clear(c.byISBN)
	for i, b := range c.books {
		c.byISBN[b.ISBN] = i
	}
}
