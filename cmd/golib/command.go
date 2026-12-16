package main

import (
	"errors"
	"fmt"
	"io"
)

var errImportUsage = errors.New("cách dùng: import <tên trong data/>")

func runCommand(name string, args []string, out, errOut io.Writer) int {
	switch name {
	case "import":
		if err := importCommand(args, out); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	case "import-demo":
		if err := runImportDemo(args, out); err != nil {
			fmt.Fprintln(errOut, err)
			return 2
		}
	default:
		fmt.Fprintf(errOut, "lệnh không hợp lệ: %q\ncách dùng: golib [import <tên trong data/> | import-demo <nguồn>...]\n", name)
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
