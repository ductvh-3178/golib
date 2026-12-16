package importer

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errChecksum = errors.New("kho-b: checksum mismatch")

func importFrom(ctx context.Context, st *SafeStore, name string, delay time.Duration, line string) error {
	if _, err := FetchSource(ctx, name, delay); err != nil {
		return err
	}
	b, err := parseLine(line)
	if err != nil {
		return err
	}
	st.Add(b)
	return nil
}

func TestGroupImportStopsOnFirstError(t *testing.T) {
	st := NewSafeStore()
	start := time.Now()
	g, ctx := WithContext(t.Context())
	g.Go(func() error {
		return importFrom(ctx, st, "kho-a", 10*time.Millisecond, "9786041000001;Go;2015")
	})
	g.Go(func() error {
		if _, err := FetchSource(ctx, "kho-b", 20*time.Millisecond); err != nil {
			return err
		}
		return errChecksum
	})
	g.Go(func() error {
		return importFrom(ctx, st, "kho-c", time.Hour, "9786041000003;C;1978")
	})

	err := g.Wait()
	elapsed := time.Since(start)
	t.Logf("g.Wait() = %v (sau %v)", err, elapsed.Round(time.Millisecond))
	if !errors.Is(err, errChecksum) {
		t.Errorf("Wait() = %v, want %v", err, errChecksum)
	}
	if elapsed >= 100*time.Millisecond {
		t.Errorf("Wait() took %v, want under 100ms", elapsed)
	}
	if _, ok := st.Get("9786041000001"); !ok || st.Len() != 1 {
		t.Errorf("store has %d books (kho-a present: %v), want only kho-a's book", st.Len(), ok)
	}
}

func TestGroupWithoutErrorCancelsContextAfterWait(t *testing.T) {
	g, ctx := WithContext(t.Context())
	for range 3 {
		g.Go(func() error { return ctx.Err() })
	}
	if err := g.Wait(); err != nil {
		t.Errorf("Wait() = %v, want nil", err)
	}
	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Errorf("ctx.Err() after Wait = %v, want Canceled", ctx.Err())
	}
}

func TestZeroGroupReturnsError(t *testing.T) {
	var g Group
	g.Go(func() error { return nil })
	g.Go(func() error { return errChecksum })
	if err := g.Wait(); !errors.Is(err, errChecksum) {
		t.Errorf("Wait() = %v, want %v", err, errChecksum)
	}
}
