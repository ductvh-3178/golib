package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ductvh-3178/golib/internal/catalog"
	"github.com/ductvh-3178/golib/internal/store"
)

var testKeys = map[string]int{"k-alice": 1, "k-bob": 2}

func sampleLibrary() *store.MemoryLibrary {
	return store.NewMemoryLibrary(
		catalog.Book{ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Author: "Tô Hoài", Year: 1941, Copies: 2, Available: 2},
		catalog.Book{ISBN: "9786041000003", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Copies: 3, Available: 0},
	)
}

// request sends method target with body through h; headers are name, value
// pairs. A body goes as application/json unless headers set Content-Type.
func request(t *testing.T, h http.Handler, method, target, body string, headers ...string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeBody[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("body %q: %v", rec.Body.String(), err)
	}
	return v
}

func TestListBooks(t *testing.T) {
	cases := []struct {
		name string
		lib  *store.MemoryLibrary
		want string
	}{
		{"hai sách theo thứ tự id", sampleLibrary(), `[{"id":1,"isbn":"9786041000001","title":"Dế Mèn phiêu lưu ký","author":"Tô Hoài","year":1941,"genre":"fiction","copies":2,"available":2},` +
			`{"id":2,"isbn":"9786041000003","title":"Số Đỏ","author":"Vũ Trọng Phụng","year":1936,"genre":"fiction","copies":3,"available":0}]`},
		{"kho rỗng là mảng rỗng, không phải null", store.NewMemoryLibrary(), "[]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := request(t, NewAPI(tc.lib, nil, testKeys).Routes(), "GET", "/books", "")
			if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != tc.want {
				t.Errorf("GET /books = %d %s, want 200 %s", rec.Code, rec.Body, tc.want)
			}
		})
	}
}

func TestBooksOverNetwork(t *testing.T) {
	srv := httptest.NewServer(NewAPI(sampleLibrary(), nil, testKeys).Handler())
	defer srv.Close()
	resp, err := srv.Client().Get(srv.URL + "/books/1")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var b catalog.Book
	if err := json.NewDecoder(resp.Body).Decode(&b); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 || b.Title != "Dế Mèn phiêu lưu ký" {
		t.Errorf("GET /books/1 = %s %+v", resp.Status, b)
	}
}

func store3Copies() *store.MemoryLibrary {
	return store.NewMemoryLibrary(
		catalog.Book{ISBN: "9780000000011", Title: "A", Copies: 3, Available: 3},
		catalog.Book{ISBN: "9780000000012", Title: "B", Copies: 3, Available: 3},
		catalog.Book{ISBN: "9780000000013", Title: "C", Copies: 3, Available: 3},
	)
}
