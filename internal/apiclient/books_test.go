package apiclient

import (
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func withTimeout(t *testing.T, d time.Duration) {
	t.Helper()
	saved := httpClient
	httpClient = &http.Client{Timeout: d}
	t.Cleanup(func() { httpClient = saved })
}

func TestListBooks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/books" {
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, `[{"id":1,"title":"Số Đỏ","author":"Vũ Trọng Phụng","available":3}]`)
	}))
	defer srv.Close()

	for _, base := range []string{srv.URL, srv.URL + "/"} {
		got, err := ListBooks(base)
		want := []Book{{ID: 1, Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Available: 3}}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("ListBooks(%q) = %+v, %v; want %+v", base, got, err, want)
		}
	}
}

func TestListBooksErrors(t *testing.T) {
	withTimeout(t, 200*time.Millisecond)
	cases := []struct {
		name    string
		handler http.HandlerFunc
		wantErr string
	}{
		{"404", http.NotFound, "404 Not Found"},
		{"JSON hỏng", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "[{") }, "đọc JSON"},
		{"server chậm hơn timeout", func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-time.After(5 * time.Second):
			case <-r.Context().Done():
			}
		}, "Client.Timeout exceeded"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			defer srv.Close()
			start := time.Now()
			books, err := ListBooks(srv.URL)
			t.Logf("sau %v: %v", time.Since(start).Round(time.Millisecond), err)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("ListBooks = %v, %v; want error containing %q", books, err, tc.wantErr)
			}
			if elapsed := time.Since(start); elapsed >= time.Second {
				t.Errorf("took %v, want under 1s", elapsed)
			}
		})
	}
}
