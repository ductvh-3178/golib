package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestInitDataWritesValidSeed(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "moi", "data")
	if err := InitData(dir); err != nil {
		t.Fatal(err)
	}
	books, err := LoadFile(filepath.Join(dir, "books.csv"))
	if err != nil || len(books) != 5 {
		t.Errorf("seed has %d valid books (err %v), want 5", len(books), err)
	}
}

func TestInitDataKeepsExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "books.csv")
	if err := os.WriteFile(path, []byte("của tôi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := InitData(dir); !errors.Is(err, fs.ErrExist) {
		t.Errorf("InitData = %v, want ErrExist", err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "của tôi\n" {
		t.Errorf("existing file = %q, %v", got, err)
	}
}
