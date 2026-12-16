package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"sync"
	"time"
)

const readDelay = 100 * time.Millisecond

var errImportDemoUsage = errors.New("cách dùng: golib import-demo [-mode seq|go|add] <nguồn>...")

type syncWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}

func runImportDemo(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("import-demo", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	mode := fs.String("mode", "go", "")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w\n%w", err, errImportDemoUsage)
	}
	if fs.NArg() == 0 {
		return errImportDemoUsage
	}

	var importAll func(io.Writer, []string)
	var label string
	switch *mode {
	case "seq":
		importAll, label = importSequential, "tuần tự"
	case "go":
		importAll, label = importWithGo, "wg.Go"
	case "add":
		importAll, label = importWithAddDone, "wg.Add + wg.Done"
	default:
		return fmt.Errorf("chế độ không hợp lệ: %q\n%w", *mode, errImportDemoUsage)
	}

	start := time.Now()
	importAll(&syncWriter{w: out}, fs.Args())
	fmt.Fprintf(out, "thời gian (%s): %v\n", label, time.Since(start).Round(time.Millisecond))
	fmt.Fprintln(out, "xong")
	return nil
}

func importSource(out io.Writer, name string) {
	fmt.Fprintf(out, "đang nhập %s\n", name)
	time.Sleep(readDelay)
}

func importSequential(out io.Writer, names []string) {
	for _, name := range names {
		importSource(out, name)
	}
}

func importWithGo(out io.Writer, names []string) {
	var wg sync.WaitGroup
	for _, name := range names {
		wg.Go(func() { importSource(out, name) })
	}
	wg.Wait()
}

func importWithAddDone(out io.Writer, names []string) {
	var wg sync.WaitGroup
	for _, name := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			importSource(out, name)
		}()
	}
	wg.Wait()
}
