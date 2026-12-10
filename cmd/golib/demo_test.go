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
