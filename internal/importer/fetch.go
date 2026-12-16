package importer

import (
	"context"
	"fmt"
	"time"
)

func FetchSource(ctx context.Context, name string, d time.Duration) (string, error) {
	select {
	case <-time.After(d):
		return "dữ liệu từ " + name, nil
	case <-ctx.Done():
		return "", fmt.Errorf("fetch %s: %w", name, ctx.Err())
	}
}
