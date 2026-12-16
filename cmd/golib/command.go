package main

import (
	"fmt"
	"io"
)

func runCommand(name string, args []string, out, errOut io.Writer) int {
	switch name {
	case "import-demo":
		if err := runImportDemo(args, out); err != nil {
			fmt.Fprintln(errOut, err)
			return 2
		}
	default:
		fmt.Fprintf(errOut, "lệnh không hợp lệ: %q\ncách dùng: golib [import-demo]\n", name)
		return 2
	}
	return 0
}
