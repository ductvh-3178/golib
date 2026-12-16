package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFindCSV(t *testing.T) {
	t.Chdir(t.TempDir())
	writeTree(t, ".", map[string]string{
		"a.csv": "", "kho/b.CSV": "", "kho/sau/c.csv": "", ".cache/d.csv": "", "kho/.git/e.csv": "", "note.txt": "", "csv": "",
	})
	if err := os.Mkdir("dir.csv", 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := FindCSV(".")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a.csv", "kho/b.CSV", "kho/sau/c.csv"}; !slices.Equal(got, want) {
		t.Errorf("FindCSV = %q, want %q", got, want)
	}
	if got, err := FindCSV("missing"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("FindCSV(missing) = %q, %v; want ErrNotExist", got, err)
	}
}

func TestMergeSumsCopiesOfSameISBN(t *testing.T) {
	s := NewMemoryStore()
	s.Add(sampleBooks[0])
	extra := sampleBooks[0]
	extra.Title, extra.Copies, extra.Available = "Tên khác", 3, 2
	Merge(s, []catalog.Book{extra, sampleBooks[1], sampleBooks[1]})

	first, second := sampleBooks[0], sampleBooks[1]
	first.Copies, first.Available = 5, 3
	second.Copies, second.Available = 2, 0
	if want := []catalog.Book{first, second}; !slices.Equal(s.List(), want) {
		t.Errorf("after Merge = %+v, want %+v", s.List(), want)
	}
}

func TestCopyFile(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"a.csv": "nội dung\n", "backup/a.csv": "bản cũ dài hơn bản mới\n"})
	dst := filepath.Join(dir, "backup", "a.csv")
	if err := CopyFile(filepath.Join(dir, "a.csv"), dst); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(dst); err != nil || string(got) != "nội dung\n" {
		t.Errorf("copy = %q, %v", got, err)
	}
	if err := CopyFile(filepath.Join(dir, "missing.csv"), filepath.Join(dir, "new", "x.csv")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("CopyFile(missing) = %v, want ErrNotExist", err)
	}
}
