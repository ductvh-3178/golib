package main

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
)

func TestRunImportDemo(t *testing.T) {
	cases := []struct {
		name, elapsed string
		args          []string
	}{
		{"sequential", "thời gian (tuần tự): 300ms", []string{"-mode", "seq"}},
		{"default uses wg.Go", "thời gian (wg.Go): 100ms", nil},
		{"add and done", "thời gian (wg.Add + wg.Done): 100ms", []string{"-mode", "add"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var out strings.Builder
				if err := runImportDemo(append(tc.args, "kho-a.csv", "kho-b.csv", "kho-c.csv"), &out); err != nil {
					t.Fatal(err)
				}
				lines := strings.Split(strings.TrimSpace(out.String()), "\n")
				if len(lines) != 5 {
					t.Fatalf("got %d lines, want 5:\n%s", len(lines), out.String())
				}
				slices.Sort(lines[:3])
				want := []string{"đang nhập kho-a.csv", "đang nhập kho-b.csv", "đang nhập kho-c.csv", tc.elapsed, "xong"}
				if !slices.Equal(lines, want) {
					t.Errorf("got %q, want %q", lines, want)
				}
			})
		})
	}
}

func TestRunImportDemoRejectsBadArgs(t *testing.T) {
	for _, args := range [][]string{nil, {"-mode", "seq"}, {"-mode", "nope", "kho-a.csv"}, {"-x", "kho-a.csv"}} {
		var out strings.Builder
		if err := runImportDemo(args, &out); !errors.Is(err, errImportDemoUsage) {
			t.Errorf("runImportDemo(%q) = %v, want usage error", args, err)
		}
		if out.Len() != 0 {
			t.Errorf("runImportDemo(%q) printed %q before failing", args, out.String())
		}
	}
}
