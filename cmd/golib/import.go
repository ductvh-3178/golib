package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ductvh-3178/golib/internal/catalog"
	"github.com/ductvh-3178/golib/internal/store"
)

func importDir(out io.Writer, lib *library, root string) error {
	paths, err := store.FindCSV(root)
	if err != nil {
		return fmt.Errorf("nhập %s: %w", root, err)
	}
	var books, files int
	var errs []error
	for _, path := range paths {
		if lib.owns(path) {
			continue
		}
		n, err := importFile(lib, path)
		if err != nil {
			errs = append(errs, fmt.Errorf("nhập %s: %w", path, err))
			continue
		}
		books += n
		files++
		if err := store.CopyFile(path, filepath.Join(lib.dataDir, "backup", filepath.Base(path))); err != nil {
			errs = append(errs, fmt.Errorf("sao lưu %s: %w", path, err))
		}
	}
	fmt.Fprintf(out, "đã nhập %d sách từ %d file\n", books, files)
	return errors.Join(errs...)
}

func importFile(lib *library, path string) (int, error) {
	books, err := readCSV(path)
	if err != nil {
		return 0, err
	}
	store.Merge(lib.books, books)
	return len(books), nil
}

func readCSV(path string) ([]catalog.Book, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return store.ReadBooks(f)
}

// owns reports whether path is golib's own catalog or a backup: importing
// those would count books twice and overwrite a backup with itself.
func (l *library) owns(path string) bool {
	rel, err := filepath.Rel(l.dataDir, path)
	return err == nil && (rel == "books.csv" || strings.HasPrefix(rel, "backup"+string(filepath.Separator)))
}
