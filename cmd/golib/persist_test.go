package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func session(t *testing.T, dir, script string) string {
	t.Helper()
	lib, err := openLibrary(dir)
	if err != nil {
		t.Fatal(err)
	}
	lib.now = func() time.Time { return testNow }
	var out strings.Builder
	if err := run(t.Context(), strings.NewReader(script), &out, lib); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestBooksSurviveRestart(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	got := session(t, dir, "list\nadd 9786041000006;Tội ác, hình phạt;Dostoevsky;1866;Fiction;2\nborrow 1 1\nquit\n")
	if want := "catalog rỗng\nđã thêm sách 1: Tội ác, hình phạt\nđã mượn: Tội ác, hình phạt, còn 1/2\nphiếu #1: mượn 08/10/2026 lúc 09:30, hạn trả 22/10/2026\ntạm biệt\n"; got != want {
		t.Errorf("first session = %q, want %q", got, want)
	}
	if got, want := session(t, dir, "list\n"), "1. Tội ác, hình phạt [9786041000006] còn 1/2\ntạm biệt\n"; got != want {
		t.Errorf("second session = %q, want %q", got, want)
	}
}

func TestAddRejectsBadInput(t *testing.T) {
	out := session(t, t.TempDir(), strings.Join([]string{
		"add 9786041000006;Go;A;2015;Tech;1",
		"add 9786041000006;Go lần 2;A;2015;Tech;1",
		"add",
		"add 123;Go;A;2015;Tech;1",
		"add 9786041000007;Go;A;x;Cooking;1",
		"add 9786041000008;Go;A;2015;Tech;0",
		"list",
	}, "\n"))
	if n := strings.Count(out, "không thêm được sách"); n != 5 {
		t.Errorf("%d rejections, want 5:\n%s", n, out)
	}
	if !strings.HasSuffix(out, "1. Go [9786041000006] còn 1/1\ntạm biệt\n") {
		t.Errorf("only the first book should be listed:\n%s", out)
	}
}

func TestReportFileHasOneLinePerBook(t *testing.T) {
	dir := t.TempDir()
	lib := newLibrary(dir, defaultBooks(), nil)
	if err := run(t.Context(), strings.NewReader("report\n"), &strings.Builder{}, lib); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "report.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if n := bytes.Count(data, []byte("\n")); n != 5 {
		t.Errorf("report has %d lines, want 5", n)
	}
}

func TestMalformedCatalogIsNotOpened(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "books.csv"), []byte("hỏng\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := openLibrary(dir); err == nil {
		t.Error("openLibrary accepted a malformed books.csv")
	}
}
