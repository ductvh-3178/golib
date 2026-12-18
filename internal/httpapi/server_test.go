package httpapi

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
	"github.com/ductvh-3178/golib/internal/store"
)

func sampleStore() *store.MemoryStore {
	st := store.NewMemoryStore()
	st.Add(catalog.Book{Title: "Dế Mèn phiêu lưu ký", Author: "Tô Hoài", Copies: 2, Available: 2})
	st.Add(catalog.Book{Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Copies: 3, Available: 0})
	return st
}

func serve(t *testing.T, h http.Handler, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

func TestWrongMethodGets405WithAllow(t *testing.T) {
	rec := serve(t, NewMux(sampleStore()), http.MethodPost, "/health")
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("POST /health = %d Allow=%q, want 405 Allow=\"GET, HEAD\"", rec.Code, rec.Header().Get("Allow"))
	}
}

func TestBooksJSON(t *testing.T) {
	cases := []struct {
		name  string
		store *store.MemoryStore
		want  string
	}{
		{"hai sách", sampleStore(), `[{"id":1,"title":"Dế Mèn phiêu lưu ký","author":"Tô Hoài","available":2},` +
			`{"id":2,"title":"Số Đỏ","author":"Vũ Trọng Phụng","available":0}]` + "\n"},
		{"kho rỗng là mảng rỗng, không phải null", store.NewMemoryStore(), "[]\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := serve(t, NewMux(tc.store), http.MethodGet, "/books")
			if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" {
				t.Errorf("GET /books = %d %q", rec.Code, rec.Header().Get("Content-Type"))
			}
			if rec.Body.String() != tc.want {
				t.Errorf("body = %s, want %s", rec.Body, tc.want)
			}
		})
	}
}

func TestNewServerSetsEveryLimit(t *testing.T) {
	srv := NewServer(":0", http.NotFoundHandler())
	if srv.ReadHeaderTimeout <= 0 || srv.ReadTimeout <= 0 || srv.WriteTimeout <= 0 || srv.IdleTimeout <= 0 || srv.MaxHeaderBytes <= 0 {
		t.Errorf("unset limit in %+v", srv)
	}
	if srv.WriteTimeout <= slowDelay {
		t.Errorf("WriteTimeout %v would cut off /debug/slow (%v)", srv.WriteTimeout, slowDelay)
	}
}

func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().String()
}

func TestRunFinishesInFlightRequestOnShutdown(t *testing.T) {
	addr := freeAddr(t)
	started, release := make(chan struct{}), make(chan struct{})
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		io.WriteString(w, "done")
	})
	ctx, cancel := context.WithCancel(t.Context())
	runErr := make(chan error, 1)
	go func() { runErr <- Run(ctx, NewServer(addr, h)) }()

	body := make(chan string, 1)
	go func() {
		var resp *http.Response
		var err error
		for range 100 {
			if resp, err = http.Get("http://" + addr + "/"); err == nil {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		if err != nil {
			body <- "error: " + err.Error()
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		body <- string(b)
	}()

	select {
	case <-started:
	case err := <-runErr:
		t.Fatalf("Run returned %v before serving", err)
	case <-time.After(5 * time.Second):
		t.Fatal("request never reached the handler")
	}
	cancel()
	select {
	case err := <-runErr:
		t.Fatalf("Run returned %v while a request was in flight", err)
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	if got := <-body; got != "done" {
		t.Errorf("client got %q, want done", got)
	}
	if err := <-runErr; err != nil {
		t.Errorf("Run = %v, want nil after graceful shutdown", err)
	}
}

func TestRunReportsListenError(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if err := Run(t.Context(), NewServer(ln.Addr().String(), http.NotFoundHandler())); err == nil {
		t.Error("Run on a busy port returned nil")
	}
}
