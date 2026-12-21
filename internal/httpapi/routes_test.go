package httpapi

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

// newTestAPI serves sampleLibrary with testKeys and logs into the returned
// buffer, which is printed when the test fails.
func newTestAPI(t *testing.T) (*API, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("log:\n%s", buf.String())
		}
	})
	return NewAPI(sampleLibrary(), slog.New(slog.NewTextHandler(&buf, nil)), testKeys), &buf
}

type routeCase struct {
	name           string
	method, target string
	body, key      string
	status         int
	allow          string
	location       string
	bodyHas        string
}

var routeCases = []routeCase{
	{name: "200 sách theo id", method: "GET", target: "/books/1", status: 200, bodyHas: `"title":"Dế Mèn phiêu lưu ký"`},
	{name: "200 danh sách", method: "GET", target: "/books", status: 200, bodyHas: `"id":2`},
	{name: "200 health", method: "GET", target: "/health", status: 200, bodyHas: `{"status":"ok"}`},
	{name: "200 HEAD theo GET", method: "HEAD", target: "/books/1", status: 200},
	{name: "400 id chữ", method: "GET", target: "/books/abc", status: 400, bodyHas: `"id must be a positive integer"`},
	{name: "400 id 0", method: "GET", target: "/books/0", status: 400, bodyHas: `"id must be a positive integer"`},
	{name: "400 body hỏng", method: "POST", target: "/books", body: `{"isbn":`, key: "k-alice", status: 400, bodyHas: `"invalid JSON body"`},
	{name: "404 id không có", method: "GET", target: "/books/99", status: 404, bodyHas: `"book not found"`},
	{name: "404 path lạ", method: "GET", target: "/authors", status: 404},
	{name: "404 path dài hơn", method: "GET", target: "/books/1/extra", status: 404},
	{name: "405 DELETE sách", method: "DELETE", target: "/books/1", status: 405, allow: "GET, HEAD"},
	{name: "405 PUT danh sách", method: "PUT", target: "/books", status: 405, allow: "GET, HEAD, POST"},
	{name: "405 GET loans", method: "GET", target: "/loans", status: 405, allow: "POST"},
	{name: "401 mượn không key", method: "POST", target: "/loans", body: `{"book_id":1}`, status: 401, bodyHas: `"missing or invalid API key"`},
	{name: "401 thêm sách key sai", method: "POST", target: "/books", body: `{"isbn":"9780000000001"}`, key: "k-mallory", status: 401},
	{name: "201 thêm sách", method: "POST", target: "/books", body: `{"isbn":"9780000000001"}`, key: "k-alice", status: 201, location: "/books/3", bodyHas: `"id":3`},
	{name: "201 mượn sách", method: "POST", target: "/loans", body: `{"book_id":1}`, key: "k-bob", status: 201, bodyHas: `"MemberID":2`},
	{name: "409 ISBN trùng", method: "POST", target: "/books", body: `{"isbn":"9786041000001"}`, key: "k-alice", status: 409, bodyHas: `"isbn already exists"`},
	{name: "409 sách hết bản", method: "POST", target: "/loans", body: `{"book_id":2}`, key: "k-alice", status: 409, bodyHas: `"no copies available"`},
	{name: "500 do panic", method: "GET", target: "/debug/panic", status: 500, bodyHas: `{"error":"internal error"}`},
}

func TestRoutes(t *testing.T) {
	for _, tc := range routeCases {
		t.Run(tc.name, func(t *testing.T) {
			api, _ := newTestAPI(t)
			checkRoute(t, api.Handler(), tc)
		})
	}
}

func checkRoute(t *testing.T, h http.Handler, tc routeCase) {
	t.Helper()
	var headers []string
	if tc.key != "" {
		headers = []string{APIKeyHeader, tc.key}
	}
	rec := request(t, h, tc.method, tc.target, tc.body, headers...)
	if rec.Code != tc.status {
		t.Errorf("%s %s = %d, want %d (body %q)", tc.method, tc.target, rec.Code, tc.status, rec.Body)
	}
	if got := rec.Header().Get("Allow"); got != tc.allow {
		t.Errorf("Allow = %q, want %q", got, tc.allow)
	}
	if got := rec.Header().Get("Location"); got != tc.location {
		t.Errorf("Location = %q, want %q", got, tc.location)
	}
	if !strings.Contains(rec.Body.String(), tc.bodyHas) {
		t.Errorf("body = %q, want it to contain %s", rec.Body, tc.bodyHas)
	}
}

func TestPanicIsLoggedWithStatus500(t *testing.T) {
	api, buf := newTestAPI(t)
	request(t, api.Handler(), "GET", "/debug/panic", "")
	log := buf.String()
	if !strings.Contains(log, "level=ERROR msg=panic value=boom") {
		t.Error("log lacks the panic line")
	}
	if !strings.Contains(log, "level=INFO msg=request method=GET path=/debug/panic status=500 ") {
		t.Error("log lacks a request line with status=500")
	}
}
