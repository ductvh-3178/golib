package importer

import (
	"context"
	"sync"

	"github.com/ductvh-3178/golib/internal/catalog"
)

// Pipeline parses lines with the given number of parallel parse stages and
// drops malformed ones. Order is not preserved. The caller must drain the
// returned channel or cancel ctx, otherwise the stages never exit.
func Pipeline(ctx context.Context, parsers int, lines ...string) <-chan catalog.Book {
	in := gen(ctx, lines...)
	stages := make([]<-chan catalog.Book, max(parsers, 1))
	for i := range stages {
		stages[i] = parseStage(ctx, in)
	}
	return merge(ctx, stages...)
}

func gen(ctx context.Context, lines ...string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, line := range lines {
			select {
			case out <- line:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func parseStage(ctx context.Context, in <-chan string) <-chan catalog.Book {
	out := make(chan catalog.Book)
	go func() {
		defer close(out)
		for line := range in {
			b, err := parseLine(line)
			if err != nil {
				continue
			}
			select {
			case out <- b:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func merge(ctx context.Context, stages ...<-chan catalog.Book) <-chan catalog.Book {
	out := make(chan catalog.Book)
	var wg sync.WaitGroup
	for _, stage := range stages {
		wg.Go(func() {
			for b := range stage {
				select {
				case out <- b:
				case <-ctx.Done():
					return
				}
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
