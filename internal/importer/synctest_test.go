package importer

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestFetchTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()

		_, err := FetchSource(ctx, "kho-cham", time.Hour)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("err = %v, want DeadlineExceeded", err)
		}
		if got := time.Since(start); got != 5*time.Second {
			t.Errorf("returned after %v, want exactly 5s", got)
		}
	})
}

func TestPipelineCancelNoLeak(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		books := Pipeline(ctx, 3, catalogLines(100, 100)...)
		if _, ok := <-books; !ok {
			t.Fatal("pipeline closed before sending a book")
		}
		synctest.Wait()
		cancel()
	})
}

func TestGroupCancelsSiblingsOnFirstError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g, ctx := WithContext(t.Context())
		var siblingErr error
		g.Go(func() error {
			time.Sleep(20 * time.Millisecond)
			return errChecksum
		})
		g.Go(func() error {
			_, siblingErr = FetchSource(ctx, "kho-c", time.Hour)
			return siblingErr
		})

		synctest.Sleep(19 * time.Millisecond)
		if ctx.Err() != nil {
			t.Fatalf("context canceled before any task failed: %v", ctx.Err())
		}
		synctest.Sleep(time.Millisecond)
		if !errors.Is(siblingErr, context.Canceled) {
			t.Errorf("sibling error = %v, want Canceled", siblingErr)
		}
		if err := g.Wait(); !errors.Is(err, errChecksum) {
			t.Errorf("Wait() = %v, want %v", err, errChecksum)
		}
	})
}
