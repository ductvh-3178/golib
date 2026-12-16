package store

import (
	"embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

//go:embed seed
var seedFS embed.FS

// InitData creates dir/books.csv from the embedded sample catalog. It returns
// an error matching fs.ErrExist, and changes nothing, if the file is present.
func InitData(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("tạo dữ liệu mẫu: %w", err)
	}
	path := filepath.Join(dir, "books.csv")
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("tạo dữ liệu mẫu: %w", err)
	}
	err = copySeed(out)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(path)
		return fmt.Errorf("tạo dữ liệu mẫu: %w", err)
	}
	return nil
}

func copySeed(w io.Writer) error {
	in, err := seedFS.Open("seed/books.csv")
	if err != nil {
		return err
	}
	defer in.Close()
	_, err = io.Copy(w, in)
	return err
}
