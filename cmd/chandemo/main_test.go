package main

import (
	"slices"
	"strings"
	"testing"
	"testing/synctest"
)

func TestGenSendsInOrderAndCloses(t *testing.T) {
	for _, want := range [][]string{nil, {"a"}, {"a", "b", "c"}} {
		synctest.Test(t, func(t *testing.T) {
			var got []string
			for line := range gen(want...) {
				got = append(got, line)
			}
			if !slices.Equal(got, want) {
				t.Errorf("gen(%q) sent %q", want, got)
			}
		})
	}
}

func TestFetchDemo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out strings.Builder
		fetchDemo(&out)
		want := "dữ liệu từ kho-nhanh\n" +
			"lỗi: fetch kho-cham: context deadline exceeded\n" +
			"errors.Is(err, context.DeadlineExceeded): true\n"
		if got := out.String(); got != want {
			t.Errorf("got:\n%s\nwant:\n%s", got, want)
		}
	})
}

func TestNotifyDemo(t *testing.T) {
	ready := make(chan string, 1)
	ready <- "kho-a xong"
	cases := []struct {
		name   string
		notify chan string
		want   string
	}{
		{"empty channel does not block", make(chan string), "chưa có thông báo\n"},
		{"pending message", ready, "thông báo: kho-a xong\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			notifyDemo(&out, tc.notify)
			if out.String() != tc.want {
				t.Errorf("got %q, want %q", out.String(), tc.want)
			}
		})
	}
}
