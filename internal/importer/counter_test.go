package importer

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestCounterRace(t *testing.T) {
	var n atomic.Int64
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() { n.Add(1) })
	}
	wg.Wait()
	if got := n.Load(); got != 1000 {
		t.Errorf("n = %d, want 1000", got)
	}
}
