package httpapi

import (
	"bytes"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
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

type routeWant struct {
	status   int
	allow    string
	location string
	bodyHas  string
}

func (w routeWant) String() string {
	s := strconv.Itoa(w.status)
	if w.allow != "" {
		s += " Allow: " + w.allow
	}
	if w.location != "" {
		s += " Location: " + w.location
	}
	return s
}

// routeCase is one request and what Routes answers. When chi answers
// differently, chi holds its answer and note says why.
type routeCase struct {
	name           string
	method, target string
	body, key      string
	routeWant
	chi  *routeWant
	note string
}

var routeCases = []routeCase{
	{name: "200 sách theo id", method: "GET", target: "/books/1", routeWant: routeWant{status: 200, bodyHas: `"title":"Dế Mèn phiêu lưu ký"`}},
	{name: "200 danh sách", method: "GET", target: "/books", routeWant: routeWant{status: 200, bodyHas: `"id":2`}},
	{name: "200 health", method: "GET", target: "/health", routeWant: routeWant{status: 200, bodyHas: `{"db":"up","status":"ok"}`}},
	{name: "200 HEAD theo GET", method: "HEAD", target: "/books/1", routeWant: routeWant{status: 200},
		chi: &routeWant{status: 405, allow: "DELETE, GET"}, note: "ServeMux cho HEAD chạy theo route GET; chi chỉ khớp đúng method đã đăng ký"},
	{name: "400 id chữ", method: "GET", target: "/books/abc", routeWant: routeWant{status: 400, bodyHas: `"id must be a positive integer"`}},
	{name: "400 id 0", method: "GET", target: "/books/0", routeWant: routeWant{status: 400, bodyHas: `"id must be a positive integer"`}},
	{name: "400 body hỏng", method: "POST", target: "/books", body: `{"isbn":`, key: "k-alice", routeWant: routeWant{status: 400, bodyHas: `"JSON bị cắt cụt"`}},
	{name: "404 id không có", method: "GET", target: "/books/99", routeWant: routeWant{status: 404, bodyHas: `"book not found"`}},
	{name: "404 path lạ", method: "GET", target: "/authors", routeWant: routeWant{status: 404}},
	{name: "404 path dài hơn", method: "GET", target: "/books/1/extra", routeWant: routeWant{status: 404}},
	{name: "405 PUT sách", method: "PUT", target: "/books/1", routeWant: routeWant{status: 405, allow: "DELETE, GET, HEAD"},
		chi: &routeWant{status: 405, allow: "DELETE, GET"}, note: "chi không tự thêm HEAD vào Allow"},
	{name: "204 xoá sách", method: "DELETE", target: "/books/1", key: "k-alice", routeWant: routeWant{status: 204}},
	{name: "401 xoá sách không key", method: "DELETE", target: "/books/1", routeWant: routeWant{status: 401, bodyHas: `"missing or invalid API key"`}},
	{name: "404 xoá sách không có", method: "DELETE", target: "/books/99", key: "k-alice", routeWant: routeWant{status: 404, bodyHas: `"book not found"`}},
	{name: "409 xoá sách đang cho mượn", method: "DELETE", target: "/books/2", key: "k-alice", routeWant: routeWant{status: 409, bodyHas: `"book has copies on loan"`}},
	{name: "405 PUT danh sách", method: "PUT", target: "/books", routeWant: routeWant{status: 405, allow: "GET, HEAD, POST"},
		chi: &routeWant{status: 405, allow: "GET, POST"}, note: "chi không tự thêm HEAD vào Allow"},
	{name: "405 GET loans", method: "GET", target: "/loans", routeWant: routeWant{status: 405, allow: "POST"}},
	{name: "401 mượn không key", method: "POST", target: "/loans", body: `{"book_id":1}`, routeWant: routeWant{status: 401, bodyHas: `"missing or invalid API key"`}},
	{name: "401 thêm sách key sai", method: "POST", target: "/books", body: `{"isbn":"9780000000001","title":"Go","copies":1}`, key: "k-mallory", routeWant: routeWant{status: 401}},
	{name: "201 thêm sách", method: "POST", target: "/books", body: `{"isbn":"9780000000001","title":"Go","copies":1}`, key: "k-alice", routeWant: routeWant{status: 201, location: "/books/3", bodyHas: `"id":3`}},
	{name: "201 mượn sách", method: "POST", target: "/loans", body: `{"book_id":1}`, key: "k-bob", routeWant: routeWant{status: 201, bodyHas: `"member_id":2`}},
	{name: "409 ISBN trùng", method: "POST", target: "/books", body: `{"isbn":"9786041000001","title":"Go","copies":1}`, key: "k-alice", routeWant: routeWant{status: 409, bodyHas: `"isbn already exists"`}},
	{name: "409 sách hết bản", method: "POST", target: "/loans", body: `{"book_id":2}`, key: "k-alice", routeWant: routeWant{status: 409, bodyHas: `"no copies available"`}},
	{name: "307 path có //", method: "GET", target: "/books//1", routeWant: routeWant{status: 307, location: "/books/1"},
		chi: &routeWant{status: 404, bodyHas: "404 page not found"}, note: "ServeMux làm sạch path rồi chuyển hướng; chi không làm sạch (cần middleware.CleanPath)"},
	{name: "200 id mã hoá %31", method: "GET", target: "/books/%31", routeWant: routeWant{status: 200, bodyHas: `"id":1`},
		chi: &routeWant{status: 400, bodyHas: `"id must be a positive integer"`}, note: "chi định tuyến theo RawPath và không giải mã {id}; ServeMux giải mã trước"},
	{name: "200 admin stats", method: "GET", target: "/admin/stats", key: "k-alice", routeWant: routeWant{status: 200, bodyHas: `{"books":2,"copies":5,"available":2,"on_loan":3}`}},
	{name: "200 admin path mã hoá %73tats", method: "GET", target: "/admin/%73tats", key: "k-alice", routeWant: routeWant{status: 200},
		chi: &routeWant{status: 404}, note: "chi định tuyến theo RawPath nên %73tats không khớp /stats"},
	{name: "200 HEAD admin stats", method: "HEAD", target: "/admin/stats", key: "k-alice", routeWant: routeWant{status: 200},
		chi: &routeWant{status: 405, allow: "GET"}, note: "ServeMux cho HEAD chạy theo route GET; chi chỉ khớp đúng method đã đăng ký"},
	{name: "401 admin không key", method: "GET", target: "/admin/stats", routeWant: routeWant{status: 401, bodyHas: `"missing or invalid API key"`}},
	{name: "401 admin path lạ không key", method: "GET", target: "/admin/nope", routeWant: routeWant{status: 401}},
	{name: "404 admin path lạ có key", method: "GET", target: "/admin/nope", key: "k-alice", routeWant: routeWant{status: 404}},
	{name: "405 POST admin stats", method: "POST", target: "/admin/stats", key: "k-alice", routeWant: routeWant{status: 405, allow: "GET, HEAD"},
		chi: &routeWant{status: 405, allow: "GET"}, note: "chi không tự thêm HEAD vào Allow"},
	{name: "307 /admin thiếu gạch chéo", method: "GET", target: "/admin", key: "k-alice", routeWant: routeWant{status: 307, location: "/admin/"},
		chi: &routeWant{status: 404}, note: "ServeMux chuyển /admin sang mẫu /admin/; chi.Route không có trang gốc"},
	{name: "204 admin xoá sách", method: "DELETE", target: "/admin/books/1", key: "k-alice", routeWant: routeWant{status: 204}},
	{name: "409 admin xoá sách đang cho mượn", method: "DELETE", target: "/admin/books/2", key: "k-alice", routeWant: routeWant{status: 409, bodyHas: `"book has copies on loan"`}},
	{name: "404 admin xoá sách không có", method: "DELETE", target: "/admin/books/99", key: "k-alice", routeWant: routeWant{status: 404, bodyHas: `"book not found"`}},
	{name: "400 admin xoá id chữ", method: "DELETE", target: "/admin/books/abc", key: "k-alice", routeWant: routeWant{status: 400}},
	{name: "200 event", method: "POST", target: "/events", body: `{"type":"loan.returned","data":{"loan_id":42}}`, routeWant: routeWant{status: 200, bodyHas: `{"result":"trả phiếu 42"}`}},
	{name: "500 do panic", method: "GET", target: "/debug/panic", routeWant: routeWant{status: 500, bodyHas: `{"error":"internal error"}`}},
}

func TestRoutes(t *testing.T) {
	routers := []struct {
		name    string
		handler func(*API) http.Handler
	}{
		{"std", (*API).Handler},
		{"chi", (*API).ChiHandler},
	}
	for _, router := range routers {
		for _, tc := range routeCases {
			t.Run(router.name+"/"+tc.name, func(t *testing.T) {
				if tc.chi != nil && tc.note == "" {
					t.Fatal("a case where chi differs needs a note saying why")
				}
				if router.name == "chi" && tc.chi != nil {
					t.Logf("khác std — std: %s | chi: %s | %s", tc.routeWant, *tc.chi, tc.note)
					tc.routeWant = *tc.chi
				}
				api, _ := newTestAPI(t)
				checkRoute(t, router.handler(api), tc)
			})
		}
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
	if got := allowSet(rec.Header().Values("Allow")); got != allowSet([]string{tc.allow}) {
		t.Errorf("Allow = %q, want %q", got, tc.allow)
	}
	if got := rec.Header().Get("Location"); got != tc.location {
		t.Errorf("Location = %q, want %q", got, tc.location)
	}
	if !strings.Contains(rec.Body.String(), tc.bodyHas) {
		t.Errorf("body = %q, want it to contain %s", rec.Body, tc.bodyHas)
	}
}

// allowSet joins Allow header lines as a sorted set: chi sends one line per
// method in map order, ServeMux one sorted line.
func allowSet(lines []string) string {
	var methods []string
	for _, line := range lines {
		for m := range strings.SplitSeq(line, ",") {
			if m = strings.TrimSpace(m); m != "" {
				methods = append(methods, m)
			}
		}
	}
	slices.Sort(methods)
	return strings.Join(methods, ", ")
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
