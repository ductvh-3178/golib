package httpapi

import (
	"net/http"
	"strings"
	"testing"
)

func TestAdminHandlerServesAdminRoutesAtRoot(t *testing.T) {
	cases := []struct {
		name, method, target, key string
		status                    int
	}{
		{"stats có key", "GET", "/stats", "k-alice", 200},
		{"stats không key", "GET", "/stats", "", 401},
		{"xoá sách có key", "DELETE", "/books/1", "k-bob", 204},
		{"xoá sách không key", "DELETE", "/books/1", "", 401},
		{"route public không có ở đây", "GET", "/books", "k-alice", 404},
		{"không lồng thêm /admin", "GET", "/admin/stats", "k-alice", 404},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api, buf := newTestAPI(t)
			var headers []string
			if tc.key != "" {
				headers = []string{APIKeyHeader, tc.key}
			}
			rec := request(t, api.AdminHandler(), tc.method, tc.target, "", headers...)
			if rec.Code != tc.status {
				t.Errorf("%s %s = %d %s, want %d", tc.method, tc.target, rec.Code, rec.Body, tc.status)
			}
			if !strings.Contains(buf.String(), "msg=request method="+tc.method+" path="+tc.target+" ") {
				t.Errorf("request was not logged:\n%s", buf)
			}
		})
	}
}

func TestDeleteBookThenGet(t *testing.T) {
	for _, router := range []struct {
		name    string
		handler func(*API) http.Handler
	}{{"std", (*API).Handler}, {"chi", (*API).ChiHandler}} {
		t.Run(router.name, func(t *testing.T) {
			api, _ := newTestAPI(t)
			checkDeleteThenGet(t, router.handler(api))
		})
	}
}

func checkDeleteThenGet(t *testing.T, h http.Handler) {
	t.Helper()
	if rec := request(t, h, "POST", "/books", `{"isbn":"9780000000001","title":"Go","copies":1}`, APIKeyHeader, "k-alice"); rec.Code != 201 {
		t.Fatalf("POST /books = %d", rec.Code)
	}
	if rec := request(t, h, "DELETE", "/admin/books/1", "", APIKeyHeader, "k-alice"); rec.Code != 204 || rec.Body.Len() != 0 {
		t.Fatalf("DELETE = %d %q, want 204 with no body", rec.Code, rec.Body)
	}
	if rec := request(t, h, "GET", "/books/1", ""); rec.Code != 404 {
		t.Errorf("GET deleted book = %d, want 404", rec.Code)
	}
	if rec := request(t, h, "DELETE", "/admin/books/1", "", APIKeyHeader, "k-alice"); rec.Code != 404 {
		t.Errorf("second DELETE = %d, want 404", rec.Code)
	}
	if got := strings.TrimSpace(request(t, h, "GET", "/admin/stats", "", APIKeyHeader, "k-alice").Body.String()); got != `{"books":2,"copies":4,"available":1,"on_loan":3}` {
		t.Errorf("stats after delete = %s", got)
	}
}
