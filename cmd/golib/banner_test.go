package main

import "testing"

func TestBanner(t *testing.T) {
	got := banner("0.1")
	want := "GoLib v0.1"
	if got != want {
		t.Errorf("banner(%q) = %q, want %q", "0.1", got, want)
	}
}
