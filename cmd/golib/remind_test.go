package main

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
	"github.com/ductvh-3178/golib/internal/remind"
)

func TestParseFlags(t *testing.T) {
	cases := []struct {
		args    []string
		want    time.Duration
		wantErr string
	}{
		{nil, 0, ""},
		{[]string{"--remind-every", "2s"}, 2 * time.Second, ""},
		{[]string{"-remind-every=1h30m"}, 90 * time.Minute, ""},
		{[]string{"--remind-every", "2"}, 0, "missing unit in duration"},
		{[]string{"--remind-every", "0s"}, 0, "chu kỳ phải lớn hơn 0"},
		{[]string{"--remind-every", "-1s"}, 0, "chu kỳ phải lớn hơn 0"},
		{[]string{"--remind-every", "2s", "list"}, 0, "tham số thừa: list"},
	}
	for _, tc := range cases {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			got, err := parseFlags(tc.args, io.Discard)
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("err = %v, want containing %q", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("remindEvery = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRemindDueSoon(t *testing.T) {
	lib := newLibrary(t.TempDir(), defaultBooks(), defaultMembers())
	borrow := func(bookID, memberID int, day int) {
		t.Helper()
		if _, err := lib.loans.BorrowAt(bookID, memberID, time.Date(2026, time.October, day, 10, 0, 0, 0, catalog.VN)); err != nil {
			t.Fatal(err)
		}
	}
	borrow(1, 1, 7)  // hạn 21/10: đã quá hạn
	borrow(3, 1, 9)  // hạn 23/10: hết ngày hạn sau 38 giờ
	borrow(5, 2, 12) // hạn 26/10: còn quá 48 giờ
	borrow(4, 2, 9)  // hạn 23/10 nhưng đã trả
	if _, err := lib.loans.ReturnAt(4, 2, time.Date(2026, time.October, 15, 10, 0, 0, 0, catalog.VN)); err != nil {
		t.Fatal(err)
	}

	var buf strings.Builder
	dropTime := func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}
	log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{ReplaceAttr: dropTime}))
	lib.remindDueSoon(log, time.Date(2026, time.October, 22, 10, 0, 0, 0, catalog.VN))

	want := "level=INFO msg=\"sắp đến hạn\" loan=2 book=\"Số Đỏ\" member=1 due=23/10/2026 left=38h0m0s\n"
	if got := buf.String(); got != want {
		t.Errorf("log =\n%q\nwant\n%q", got, want)
	}
}

func TestRunStopsWhenContextIsCancelled(t *testing.T) {
	dir := t.TempDir()
	in, w := io.Pipe()
	defer w.Close()
	ctx, cancel := context.WithCancel(t.Context())
	var out strings.Builder
	errc := make(chan error, 1)
	go func() { errc <- run(ctx, in, &out, newLibrary(dir, defaultBooks(), defaultMembers())) }()

	cancel()
	select {
	case err := <-errc:
		if err != nil {
			t.Fatalf("run = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("run kept waiting for input after cancel")
	}
	if out.String() != "tạm biệt\n" {
		t.Errorf("output = %q, want goodbye", out.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "books.csv")); err != nil {
		t.Errorf("catalog not saved on cancel: %v", err)
	}
}

func TestRemindersRunAlongsideCommands(t *testing.T) {
	lib := newLibrary(t.TempDir(), defaultBooks(), defaultMembers())
	lib.now = func() time.Time { return testNow }
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		remind.Loop(ctx, time.Microsecond, func(now time.Time) { lib.remindDueSoon(slog.New(slog.DiscardHandler), now) })
	}()

	script := strings.Repeat("borrow 1 1 --date 2026-12-10\nreturn 1 1\nborrow 3 2\nreturn 3 2\n", 200) + "quit\n"
	if err := run(t.Context(), strings.NewReader(script), io.Discard, lib); err != nil {
		t.Fatal(err)
	}
	cancel()
	<-done
}
