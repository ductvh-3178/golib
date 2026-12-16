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

func importFromData(out io.Writer, lib *library, arg string) error {
	if err := os.MkdirAll(lib.dataDir, 0o755); err != nil {
		return err
	}
	root, err := os.OpenRoot(lib.dataDir)
	if err != nil {
		return err
	}
	defer root.Close()

	names, err := csvNames(root, lib.nameInData(arg))
	if err != nil {
		return fmt.Errorf("nhập %s: %w", arg, err)
	}
	var books, files int
	var errs []error
	for _, name := range names {
		if isOwnFile(name) {
			continue
		}
		n, err := importFile(lib, root, name)
		if err != nil {
			errs = append(errs, fmt.Errorf("nhập %s: %w", name, err))
			continue
		}
		books += n
		files++
		if err := store.CopyFile(root, name, filepath.Join("backup", filepath.Base(name))); err != nil {
			errs = append(errs, fmt.Errorf("sao lưu %s: %w", name, err))
		}
	}
	fmt.Fprintf(out, "đã nhập %d sách từ %d file\n", books, files)
	return errors.Join(errs...)
}

// nameInData turns "data/import" into "import" so both spellings work.
func (l *library) nameInData(arg string) string {
	name, dir := filepath.Clean(arg), filepath.Clean(l.dataDir)
	if name == dir {
		return "."
	}
	return strings.TrimPrefix(name, dir+string(filepath.Separator))
}

func csvNames(root *os.Root, name string) ([]string, error) {
	info, err := root.Stat(name)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return []string{name}, nil
	}
	paths, err := store.FindCSV(filepath.Join(root.Name(), name))
	if err != nil {
		return nil, err
	}
	for i, path := range paths {
		if paths[i], err = filepath.Rel(root.Name(), path); err != nil {
			return nil, err
		}
	}
	return paths, nil
}

func importFile(lib *library, root *os.Root, name string) (int, error) {
	books, err := readCSV(root, name)
	if err != nil {
		return 0, err
	}
	store.Merge(lib.books, books)
	return len(books), nil
}

func readCSV(root *os.Root, name string) ([]catalog.Book, error) {
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return store.ReadBooks(f)
}

// isOwnFile reports whether name is golib's own catalog or a backup: importing
// those would count books twice and overwrite a backup with itself.
func isOwnFile(name string) bool {
	return name == "books.csv" || strings.HasPrefix(name, "backup"+string(filepath.Separator))
}
