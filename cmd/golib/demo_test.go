package main

import (
	"strings"
	"testing"
)

func TestMethodDemo(t *testing.T) {
	var out strings.Builder
	methodDemo(&out)
	want := "true\ntrue\nfalse\n#1 Go (2023) [Tech] 0/2\nGenre(9)\n"
	if got := out.String(); got != want {
		t.Errorf("methodDemo output:\n%s\nwant:\n%s", got, want)
	}
}

func TestTypeDemo(t *testing.T) {
	var out strings.Builder
	typeDemo(&out)
	want := "int 42\n" +
		"string \"Go\"\n" +
		"Stringer Tech\n" +
		"kiểu khác float64\n" +
		"nil\n" +
		"Stringer #2 Học Go (2024) [Tech] 3/3 [ebook 12MB]\n" +
		"eb.Available: 3 -> 2\n"
	if got := out.String(); got != want {
		t.Errorf("typeDemo output:\n%s\nwant:\n%s", got, want)
	}
}

func TestShelfDemo(t *testing.T) {
	var out strings.Builder
	shelfDemo(&out)
	if got, want := out.String(), "[Go Rust]\n[2015 2018]\n"; got != want {
		t.Errorf("shelfDemo output = %q, want %q", got, want)
	}
}

func TestValidateDemo(t *testing.T) {
	var out strings.Builder
	validateDemo(&out)
	want := "ISBN: must have 13 digits\nTitle: is empty\nAvailable: must be in [0, Copies]\n" +
		"trường lỗi đầu tiên: ISBN\nValidate() == nil: true\n"
	if got := out.String(); got != want {
		t.Errorf("validateDemo output:\n%s\nwant:\n%s", got, want)
	}
}

func TestImportDemo(t *testing.T) {
	var out strings.Builder
	importDemo(&out)
	want := "nhập 2/3 dòng, 1 lỗi\n" +
		"lỗi: dòng \"bad-line\": runtime error: index out of range [1] with length 1\n"
	if got := out.String(); got != want {
		t.Errorf("importDemo output:\n%s\nwant:\n%s", got, want)
	}
}
