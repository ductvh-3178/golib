package store

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/ductvh-3178/golib/internal/catalog"
)

// LoadFile returns an empty catalog when path does not exist yet.
func LoadFile(path string) ([]catalog.Book, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("nạp catalog: %w", err)
	}
	defer f.Close()

	books, err := ReadBooks(f)
	if err != nil {
		return nil, fmt.Errorf("nạp %s: %w", path, err)
	}
	return books, nil
}

func SaveFile(path string, books []catalog.Book) error {
	return writeFile(path, func(w io.Writer) error { return WriteBooks(w, books) })
}

func SaveReport(path string, books []catalog.Book) error {
	return writeFile(path, func(w io.Writer) error { return WriteReport(w, books) })
}

func WriteReport(w io.Writer, books []catalog.Book) error {
	bw := bufio.NewWriter(w)
	for _, b := range books {
		fmt.Fprintf(bw, "%s %v\n", b.ISBN, b)
	}
	return bw.Flush()
}

func writeFile(path string, write func(io.Writer) error) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	return write(f)
}
