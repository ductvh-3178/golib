package httpapi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
	"github.com/ductvh-3178/golib/internal/store"
)

type slowImportStore struct{ *store.MemoryLibrary }

func (s slowImportStore) ImportBooks(ctx context.Context, books []catalog.Book) (int, error) {
	select {
	case <-time.After(600 * time.Millisecond):
		return s.MemoryLibrary.ImportBooks(ctx, books)
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

func TestImportOutlivesServerTimeouts(t *testing.T) {
	srv := httptest.NewUnstartedServer(NewAPI(slowImportStore{sampleLibrary()}, nil, testKeys).Handler())
	srv.Config.ReadTimeout = 200 * time.Millisecond
	srv.Config.WriteTimeout = 200 * time.Millisecond
	srv.Start()
	defer srv.Close()
	req, err := http.NewRequest("POST", srv.URL+"/books/import", strings.NewReader(`[{"isbn":"9780000000009","title":"A","copies":1}]`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(APIKeyHeader, "k-alice")
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("no answer to a slow import: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || strings.TrimSpace(string(body)) != `{"imported":1}` {
		t.Errorf("got %d %s", resp.StatusCode, body)
	}
}
