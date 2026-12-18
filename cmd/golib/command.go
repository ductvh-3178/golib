package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"

	"github.com/ductvh-3178/golib/internal/store"
)

var errImportUsage = errors.New("cách dùng: import <tên trong data/>")

func runCommand(name string, args []string, out, errOut io.Writer) int {
	switch name {
	case "import":
		if err := importCommand(args, out); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	case "init":
		if err := initCommand(out); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	case "remote-list":
		if err := runRemoteList(args, out); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	case "import-demo":
		if err := runImportDemo(args, out); err != nil {
			fmt.Fprintln(errOut, err)
			return 2
		}
	default:
		fmt.Fprintf(errOut, "lệnh không hợp lệ: %q\ncách dùng: golib [init | import <tên trong data/> | remote-list [--api URL] | import-demo <nguồn>...]\n", name)
		return 2
	}
	return 0
}

func importCommand(args []string, out io.Writer) error {
	if len(args) != 1 {
		return errImportUsage
	}
	lib, err := openLibrary(dataDir)
	if err != nil {
		return err
	}
	return errors.Join(importFromData(out, lib, args[0]), lib.save())
}

func initCommand(out io.Writer) error {
	path := filepath.Join(dataDir, "books.csv")
	err := store.InitData(dataDir)
	if errors.Is(err, fs.ErrExist) {
		fmt.Fprintf(out, "%s đã tồn tại, bỏ qua\n", path)
		return nil
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "đã tạo %s\n", path)
	return nil
}
