package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ductvh-3178/golib/internal/httpapi"
	"github.com/ductvh-3178/golib/internal/store"
)

func TestRemoteList(t *testing.T) {
	st := store.NewMemoryStore()
	for _, b := range defaultBooks() {
		st.Add(b)
	}
	srv := httptest.NewServer(httpapi.NewMux(st))
	defer srv.Close()

	var out, errOut strings.Builder
	if code := runCommand("remote-list", []string{"--api", srv.URL}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != len(defaultBooks())+1 || !strings.HasPrefix(lines[0], "1. Dế Mèn phiêu lưu ký — ") {
		t.Errorf("output:\n%s", out.String())
	}
	if want := "tổng: 5 sách từ " + srv.URL; lines[len(lines)-1] != want {
		t.Errorf("last line = %q, want %q", lines[len(lines)-1], want)
	}
}

func TestRemoteListServerDown(t *testing.T) {
	srv := httptest.NewServer(httpapi.NewMux(store.NewMemoryStore()))
	srv.Close()

	var out, errOut strings.Builder
	start := time.Now()
	code := runCommand("remote-list", []string{"--api", srv.URL}, &out, &errOut)
	if code != 1 || !strings.Contains(errOut.String(), "connection refused") {
		t.Errorf("exit %d, stderr %q; want 1 and connection refused", code, errOut.String())
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("took %v against a closed port", elapsed)
	}
}

func TestRemoteListUsage(t *testing.T) {
	for _, args := range [][]string{{"--api"}, {"--bogus"}, {"extra"}} {
		var errOut strings.Builder
		if code := runCommand("remote-list", args, &strings.Builder{}, &errOut); code != 1 || errOut.String() != errRemoteListUsage.Error()+"\n" {
			t.Errorf("remote-list %v: exit %d, stderr %q", args, code, errOut.String())
		}
	}
}
