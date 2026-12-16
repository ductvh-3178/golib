package main

import (
	"os"
	"strings"
	"testing"
)

func TestInitCommand(t *testing.T) {
	t.Chdir(t.TempDir())
	if code, out, errOut := command(t, "init"); code != 0 || out != "đã tạo data/books.csv\n" {
		t.Fatalf("first init = %d, %q, %q", code, out, errOut)
	}
	session(t, "data", "borrow 1 1\nquit\n")
	before, err := os.ReadFile("data/books.csv")
	if err != nil {
		t.Fatal(err)
	}
	if code, out, errOut := command(t, "init"); code != 0 || out != "data/books.csv đã tồn tại, bỏ qua\n" {
		t.Errorf("second init = %d, %q, %q", code, out, errOut)
	}
	if after, _ := os.ReadFile("data/books.csv"); string(after) != string(before) {
		t.Error("second init changed data/books.csv")
	}
}

func TestInitReportsRealErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("data", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out, errOut := command(t, "init"); code != 1 || out != "" || !strings.Contains(errOut, "tạo dữ liệu mẫu") {
		t.Errorf("init with data as a file = %d, %q, %q", code, out, errOut)
	}
}
