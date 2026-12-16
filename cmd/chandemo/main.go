package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/ductvh-3178/golib/internal/importer"
)

const fetchTimeout = 100 * time.Millisecond

func main() {
	genDemo(os.Stdout)
	fetchDemo(os.Stdout)
	notifyDemo(os.Stdout, make(chan string))
}

func gen(lines ...string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, line := range lines {
			out <- line
		}
	}()
	return out
}

func genDemo(out io.Writer) {
	for line := range gen("9786041000001;Go;2015", "9786041000002;Rust;2018", "9786041000003;C;1978") {
		fmt.Fprintln(out, "dòng:", line)
	}
}

func fetchDemo(out io.Writer) {
	sources := []struct {
		name  string
		delay time.Duration
	}{
		{"kho-nhanh", 50 * time.Millisecond},
		{"kho-cham", 300 * time.Millisecond},
	}
	for _, src := range sources {
		fetchOne(out, src.name, src.delay)
	}
}

func fetchOne(out io.Writer, name string, delay time.Duration) {
	ctx, cancel := context.WithTimeout(context.Background(), fetchTimeout)
	defer cancel()

	data, err := importer.FetchSource(ctx, name, delay)
	if err != nil {
		fmt.Fprintln(out, "lỗi:", err)
		fmt.Fprintln(out, "errors.Is(err, context.DeadlineExceeded):", errors.Is(err, context.DeadlineExceeded))
		return
	}
	fmt.Fprintln(out, data)
}

func notifyDemo(out io.Writer, notify <-chan string) {
	select {
	case msg := <-notify:
		fmt.Fprintln(out, "thông báo:", msg)
	default:
		fmt.Fprintln(out, "chưa có thông báo")
	}
}
