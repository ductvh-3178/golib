package store

import (
	"io"
	"os"
	"path/filepath"
)

// CopyFile copies src to dst, both relative to root, creating dst's directory.
func CopyFile(root *os.Root, src, dst string) (err error) {
	in, err := root.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := root.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := root.Create(dst)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := out.Close(); err == nil {
			err = cerr
		}
	}()
	_, err = io.Copy(out, in)
	return err
}
