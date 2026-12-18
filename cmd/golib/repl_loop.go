package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
)

// run executes REPL commands until quit, end of input or ctx is done, then
// saves the catalog. Each command holds lib.mu so reminders see whole changes.
func run(ctx context.Context, in io.Reader, out io.Writer, lib *library) error {
	lines, readErr := readLines(ctx, in)
	for {
		select {
		case <-ctx.Done():
			return lib.farewell(out)
		case line, ok := <-lines:
			if !ok {
				if err := <-readErr; err != nil {
					return fmt.Errorf("lỗi đọc lệnh: %w", err)
				}
				return lib.farewell(out)
			}
			lib.mu.Lock()
			quit := execLine(out, lib, line)
			lib.mu.Unlock()
			if quit {
				return lib.farewell(out)
			}
		}
	}
}

// readLines scans in on its own goroutine so a blocked read never holds up
// shutdown. readErr receives the scanner's error once lines is closed.
func readLines(ctx context.Context, in io.Reader) (lines <-chan string, readErr <-chan error) {
	out, errc := make(chan string), make(chan error, 1)
	go func() {
		sc := bufio.NewScanner(in)
		defer close(out)
		defer func() { errc <- sc.Err() }()
		for sc.Scan() {
			select {
			case out <- sc.Text():
			case <-ctx.Done():
				return
			}
		}
	}()
	return out, errc
}

func (l *library) farewell(out io.Writer) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.save(); err != nil {
		return err
	}
	fmt.Fprintln(out, "tạm biệt")
	return nil
}
