package catalog

import "fmt"

type EBook struct {
	Book
	FileSizeMB int
}

func (e EBook) String() string {
	return fmt.Sprintf("%s [ebook %dMB]", e.Book, e.FileSizeMB)
}
