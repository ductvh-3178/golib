package httpapi

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestNewServerSetsEveryLimit(t *testing.T) {
	srv := NewServer(":0", http.NotFoundHandler())
	if srv.ReadHeaderTimeout <= 0 || srv.ReadTimeout <= 0 || srv.WriteTimeout <= 0 || srv.IdleTimeout <= 0 || srv.MaxHeaderBytes <= 0 {
		t.Errorf("unset limit in %+v", srv)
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

func TestRunAllStopsEveryServerWhenOneFails(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	done := make(chan error, 1)
	go func() {
		done <- RunAll(t.Context(), NewServer(freeAddr(t), http.NotFoundHandler()), NewServer(busy.Addr().String(), http.NotFoundHandler()))
	}()
	select {
	case err := <-done:
		if !errors.Is(err, syscall.EADDRINUSE) {
			t.Errorf("RunAll = %v, want the bind error", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("RunAll kept the healthy server running after the other failed")
	}
}

func waitListening(t *testing.T, addr string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		conn, err := net.Dial("tcp", addr)
		if err == nil {
			conn.Close()
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s never started listening: %v", addr, err)
		}
		runtime.Gosched()
	}
}

func TestRunAllShutsDownOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	addrs := []string{freeAddr(t), freeAddr(t)}
	done := make(chan error, 1)
	go func() {
		done <- RunAll(ctx, NewServer(addrs[0], http.NotFoundHandler()), NewServer(addrs[1], http.NotFoundHandler()))
	}()
	for _, addr := range addrs {
		waitListening(t, addr)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("RunAll = %v, want nil after cancel", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("RunAll did not return after cancel")
	}
}
