package store

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func assertOnlyOldCatalog(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "books.csv" {
		t.Errorf("directory holds %v, want only books.csv", entries)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "books.csv")); err != nil || string(got) != "cũ\n" {
		t.Errorf("books.csv = %q, %v; want the old content", got, err)
	}
}

func writeNew(w io.Writer) error {
	_, err := io.WriteString(w, "mới\n")
	return err
}

func TestWriteFileAtomicReplaces(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "books.csv")
	if err := os.WriteFile(path, []byte("cũ và dài hơn\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteFileAtomic(path, writeNew); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "mới\n" {
		t.Errorf("content = %q, %v", got, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o644 {
		t.Errorf("mode = %v, want -rw-r--r--", info.Mode())
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("directory holds %v, want only books.csv", entries)
	}
}

func TestWriteFileAtomicFailures(t *testing.T) {
	errWrite := errors.New("disk full")
	cases := []struct {
		name    string
		prepare func(t *testing.T, dir string)
		target  string
		write   func(io.Writer) error
		wantErr error
	}{
		{"thư mục không tồn tại", nil, "missing/books.csv", writeNew, fs.ErrNotExist},
		{"thư mục chỉ đọc", func(t *testing.T, dir string) {
			if os.Geteuid() == 0 {
				t.Skip("root bỏ qua quyền thư mục")
			}
			if err := os.Chmod(dir, 0o555); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Chmod(dir, 0o755) })
		}, "books.csv", writeNew, fs.ErrPermission},
		{"lỗi giữa chừng khi ghi", nil, "books.csv", func(w io.Writer) error {
			return errors.Join(writeNew(w), errWrite)
		}, errWrite},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "books.csv"), []byte("cũ\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if tc.prepare != nil {
				tc.prepare(t, dir)
			}
			err := WriteFileAtomic(filepath.Join(dir, tc.target), tc.write)
			t.Log(err)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("error = %v, want %v", err, tc.wantErr)
			}
			assertOnlyOldCatalog(t, dir)
		})
	}
}

func TestWriteFileAtomicCleansUpWhenRenameFails(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "books.csv")
	if err := os.MkdirAll(filepath.Join(target, "con"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteFileAtomic(target, writeNew); err == nil {
		t.Error("replacing a directory succeeded")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("leftovers: %v", entries)
	}
}
