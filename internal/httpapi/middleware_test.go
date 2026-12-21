package httpapi

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func bufferLogger() (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return slog.New(slog.NewTextHandler(&buf, nil)), &buf
}

func TestChainRunsMiddlewaresInListedOrder(t *testing.T) {
	var order []string
	mw := func(name string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, name)
				next.ServeHTTP(w, r)
			})
		}
	}
	h := Chain(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { order = append(order, "handler") }), mw("a"), mw("b"))
	request(t, h, "GET", "/", "")
	if got := strings.Join(order, ","); got != "a,b,handler" {
		t.Errorf("order = %s, want a,b,handler", got)
	}
}

func TestStatusRecorder(t *testing.T) {
	cases := []struct {
		name    string
		handler http.HandlerFunc
		want    int
	}{
		{"WriteHeader", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(404) }, 404},
		{"chỉ Write là 200", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "x") }, 200},
		{"không ghi gì", func(w http.ResponseWriter, r *http.Request) {}, 0},
		{"WriteHeader hai lần giữ lần đầu", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(201); w.WriteHeader(500) }, 201},
		{"1xx không phải status cuối", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(103); w.WriteHeader(204) }, 204},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := &statusRecorder{ResponseWriter: httptest.NewRecorder()}
			tc.handler(rec, httptest.NewRequest("GET", "/", nil))
			if rec.status != tc.want {
				t.Errorf("status = %d, want %d", rec.status, tc.want)
			}
		})
	}

	inner := httptest.NewRecorder()
	rec := &statusRecorder{ResponseWriter: inner}
	if err := http.NewResponseController(rec).Flush(); err != nil || !inner.Flushed {
		t.Errorf("Flush through Unwrap: err = %v, flushed = %v", err, inner.Flushed)
	}
}

func TestLoggingWritesOneLinePerRequest(t *testing.T) {
	logger, buf := bufferLogger()
	h := NewAPI(sampleLibrary(), logger, testKeys).Handler()
	for _, r := range [][2]string{{"GET", "/books/1"}, {"GET", "/books/99"}, {"DELETE", "/books/1"}, {"GET", "/health"}} {
		request(t, h, r[0], r[1], "")
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	want := []string{
		`level=INFO msg=request method=GET path=/books/1 status=200 duration=`,
		`level=INFO msg=request method=GET path=/books/99 status=404 duration=`,
		`level=INFO msg=request method=DELETE path=/books/1 status=405 duration=`,
		`level=INFO msg=request method=GET path=/health status=200 duration=`,
	}
	if len(lines) != len(want) {
		t.Fatalf("%d log lines, want %d:\n%s", len(lines), len(want), buf)
	}
	for i, w := range want {
		if !regexp.MustCompile(regexp.QuoteMeta(w) + `\d+(\.\d+)?[nµm]?s$`).MatchString(lines[i]) {
			t.Errorf("line %d = %q, want it to contain %q and a duration", i, lines[i], w)
		}
	}
}

func TestRecovererAnswers500AndKeepsServing(t *testing.T) {
	logger, buf := bufferLogger()
	srv := httptest.NewServer(NewAPI(sampleLibrary(), logger, testKeys).Handler())
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/debug/panic")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 500 || string(body) != `{"error":"internal error"}`+"\n" {
		t.Errorf("GET /debug/panic = %d %q, want 500 internal error", resp.StatusCode, body)
	}
	resp, err = srv.Client().Get(srv.URL + "/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("GET /health after the panic = %v, %v; want 200", resp, err)
	}
	resp.Body.Close()

	log := buf.String()
	for _, want := range []string{"level=ERROR msg=panic value=boom", "path=/debug/panic status=500", "path=/health status=200"} {
		if !strings.Contains(log, want) {
			t.Errorf("log lacks %q:\n%s", want, log)
		}
	}
}

func TestRecovererPanicsAgain(t *testing.T) {
	cases := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{"ErrAbortHandler đi tiếp", func(w http.ResponseWriter, r *http.Request) { panic(http.ErrAbortHandler) }},
		{"panic sau khi đã gửi header thì huỷ kết nối", func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, "partial")
			panic("boom")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			logger, _ := bufferLogger()
			rec := httptest.NewRecorder()
			defer func() {
				if v := recover(); v != http.ErrAbortHandler {
					t.Errorf("recovered %v, want http.ErrAbortHandler", v)
				}
				if strings.Contains(rec.Body.String(), "internal error") {
					t.Errorf("body = %q, a 500 was written after the response started", rec.Body)
				}
			}()
			NewAPI(nil, logger, testKeys).recoverer(tc.handler).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
		})
	}
}
