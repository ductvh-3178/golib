package importer

import (
	"context"
	"sync"
)

// Group runs tasks concurrently and keeps the first error. The zero value is
// usable but cancels nothing; use WithContext to stop sibling tasks on error.
type Group struct {
	wg     sync.WaitGroup
	once   sync.Once
	err    error
	cancel context.CancelFunc
}

func WithContext(ctx context.Context) (*Group, context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	return &Group{cancel: cancel}, ctx
}

func (g *Group) Go(f func() error) {
	g.wg.Go(func() {
		if err := f(); err != nil {
			g.once.Do(func() {
				g.err = err
				g.stop()
			})
		}
	})
}

func (g *Group) Wait() error {
	g.wg.Wait()
	g.stop()
	return g.err
}

func (g *Group) stop() {
	if g.cancel != nil {
		g.cancel()
	}
}
