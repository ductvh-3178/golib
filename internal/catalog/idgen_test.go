package catalog

import (
	"slices"
	"testing"
)

func TestNewIDGen(t *testing.T) {
	books := NewIDGen(1)
	members := NewIDGen(100)
	got := []int{books(), members(), books(), members(), books()}
	want := []int{1, 100, 2, 101, 3}
	if !slices.Equal(got, want) {
		t.Errorf("interleaved IDs = %v, want %v", got, want)
	}
}
