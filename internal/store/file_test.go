package store

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ductvh-3178/golib/internal/catalog"
)

var sampleBooks = []catalog.Book{
	{ID: 1, ISBN: "9786041000001", Title: "Go, căn bản", Author: "Alan Donovan", Year: 2015, Genre: catalog.Tech, Copies: 2, Available: 1},
	{ID: 2, ISBN: "9786041000002", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Genre: catalog.Fiction, Copies: 1, Available: 0},
}

func TestLoadSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "books.csv")

	books, err := LoadFile(path)
	if err != nil || len(books) != 0 {
		t.Fatalf("LoadFile(missing) = %v, %v; want empty, nil", books, err)
	}
	for _, want := range [][]catalog.Book{sampleBooks, sampleBooks[:1], nil} {
		if err := SaveFile(path, want); err != nil {
			t.Fatal(err)
		}
		if got, err := LoadFile(path); err != nil || !slices.Equal(got, want) {
			t.Errorf("LoadFile after SaveFile = %+v, %v; want %+v", got, err, want)
		}
	}
}

func TestLoadFileErrors(t *testing.T) {
	dir := t.TempDir()
	if _, err := LoadFile(dir); err == nil {
		t.Error("LoadFile(directory) = nil error")
	}
	bad := filepath.Join(dir, "bad.csv")
	if err := os.WriteFile(bad, []byte("not a catalog\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(bad); err == nil {
		t.Error("LoadFile(malformed) = nil error")
	}
}

func TestSaveFileIntoMissingDir(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "books.csv")
	if err := SaveFile(path, sampleBooks); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("SaveFile = %v, want ErrNotExist", err)
	}
}

func TestSaveReportWritesOneLinePerBook(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.txt")
	if err := SaveReport(path, sampleBooks); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "9786041000001 #1 Go, căn bản (2015) [Tech] 1/2\n9786041000002 #2 Số Đỏ (1936) [Fiction] 0/1\n"
	if !bytes.Equal(got, []byte(want)) {
		t.Errorf("report:\n%s\nwant:\n%s", got, want)
	}
}

func TestWriteReportReportsFlushError(t *testing.T) {
	ioErr := errors.New("disk full")
	if err := WriteReport(failWriter{ioErr}, sampleBooks); !errors.Is(err, ioErr) {
		t.Errorf("WriteReport = %v, want %v", err, ioErr)
	}
}
