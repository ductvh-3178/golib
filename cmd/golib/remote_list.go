package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/ductvh-3178/golib/internal/apiclient"
)

var errRemoteListUsage = errors.New("cách dùng: golib remote-list [--api http://localhost:8080]")

func runRemoteList(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("remote-list", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	api := fs.String("api", "http://localhost:8080", "địa chỉ golib-api")
	if err := fs.Parse(args); err != nil || fs.NArg() > 0 {
		return errRemoteListUsage
	}
	books, err := apiclient.ListBooks(*api)
	if err != nil {
		return fmt.Errorf("remote-list: %w", err)
	}
	for _, b := range books {
		fmt.Fprintf(out, "%d. %s — %s, còn %d\n", b.ID, b.Title, b.Author, b.Available)
	}
	fmt.Fprintf(out, "tổng: %d sách từ %s\n", len(books), *api)
	return nil
}
