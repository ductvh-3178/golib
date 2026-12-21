package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ductvh-3178/golib/internal/apiclient"
)

func TestHealthCtx(t *testing.T) {
	t.Run("server thật trả ok", func(t *testing.T) {
		srv := httptest.NewServer(NewAPI(sampleLibrary(), nil, testKeys).Handler())
		defer srv.Close()
		if err := apiclient.Health(t.Context(), apiclient.NewClient(), srv.URL); err != nil {
			t.Errorf("Health = %v", err)
		}
	})

	t.Run("server ngủ 3 giây thì hết hạn sau 2 giây", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-time.After(3 * time.Second):
				writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
			case <-r.Context().Done():
			}
		}))
		defer srv.Close()

		start := time.Now()
		err := apiclient.Health(t.Context(), apiclient.NewClient(), srv.URL)
		elapsed := time.Since(start)
		t.Logf("sau %v: %v", elapsed.Round(time.Millisecond), err)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("err = %v, want context.DeadlineExceeded", err)
		}
		if elapsed < apiclient.HealthTimeout || elapsed > apiclient.HealthTimeout+time.Second {
			t.Errorf("returned after %v, want about %v", elapsed, apiclient.HealthTimeout)
		}
	})

	t.Run("ctx cha bị huỷ thì dừng ngay", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		}))
		defer srv.Close()
		ctx, cancel := context.WithCancel(t.Context())
		time.AfterFunc(100*time.Millisecond, cancel)
		start := time.Now()
		err := apiclient.Health(ctx, apiclient.NewClient(), srv.URL)
		if !errors.Is(err, context.Canceled) || time.Since(start) > time.Second {
			t.Errorf("after %v: err = %v, want context.Canceled quickly", time.Since(start), err)
		}
	})

	t.Run("server trả status khác ok", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, http.StatusOK, map[string]string{"status": "degraded"})
		}))
		defer srv.Close()
		if err := apiclient.Health(t.Context(), apiclient.NewClient(), srv.URL); err == nil {
			t.Error("Health accepted status degraded")
		}
	})
}

func TestNewClientClonesDefaultTransport(t *testing.T) {
	c := apiclient.NewClient()
	if c.Transport == nil || c.Transport == http.DefaultTransport {
		t.Errorf("Transport = %v, want a clone of http.DefaultTransport", c.Transport)
	}
}
