package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

type createBookCase struct {
	name         string
	body         string
	contentType  string
	wantStatus   int
	wantLocation string
	wantBody     string
}

var createBookCases = []createBookCase{
	{"hợp lệ", `{"isbn":"9780134190440","title":"Go","copies":1}`, "application/json", 201, "/books/3",
		`{"id":3,"isbn":"9780134190440","title":"Go","genre":"fiction","copies":1,"available":1}`},
	{"đủ trường, mọi bản trên kệ", `{"isbn":"9780000000002","title":" Tắt đèn ","author":"Ngô Tất Tố","year":1939,"genre":"fiction","copies":4}`, "application/json; charset=utf-8", 201, "/books/3",
		`{"id":3,"isbn":"9780000000002","title":"Tắt đèn","author":"Ngô Tất Tố","year":1939,"genre":"fiction","copies":4,"available":4}`},
	{"thiếu Content-Type", `{"isbn":"9780134190440","title":"Go","copies":1}`, "", 415, "", `{"error":"Content-Type phải là application/json"}`},
	{"Content-Type form", `{"isbn":"9780134190440","title":"Go","copies":1}`, "application/x-www-form-urlencoded", 415, "", `{"error":"Content-Type phải là application/json"}`},
	{"sai cú pháp", `{"isbn":"1",}`, "application/json", 400, "", `{"error":"JSON sai cú pháp ở byte 13"}`},
	{"bị cắt cụt", `{"isbn":`, "application/json", 400, "", `{"error":"JSON bị cắt cụt"}`},
	{"body rỗng", ``, "application/json", 400, "", `{"error":"body rỗng"}`},
	{"khoá lạ", `{"isbn":"9780134190440","title":"Go","copies":1,"id":5}`, "application/json", 400, "", `{"error":"unknown field \"id\""}`},
	{"sai kiểu", `{"isbn":9780134190440,"title":"Go","copies":1}`, "application/json", 400, "", `{"error":"trường \"isbn\" phải là string"}`},
	{"hai đối tượng", `{"isbn":"9780134190440","title":"Go","copies":1}{}`, "application/json", 400, "", `{"error":"body chỉ được chứa một đối tượng JSON"}`},
	{"vi phạm quy tắc", `{"isbn":"123","title":" ","copies":0}`, "application/json", 422, "",
		`{"error":"dữ liệu không hợp lệ","fields":{"copies":"phải từ 1 đến 1000","isbn":"phải gồm đúng 13 chữ số","title":"không được để trống"}}`},
	{"year quá lớn, NUL trong title và author", `{"isbn":"9780134190440","title":"G\u0000o","author":"\u0000","copies":1,"year":10000}`, "application/json", 422, "",
		`{"error":"dữ liệu không hợp lệ","fields":{"author":"không được chứa ký tự NUL","title":"không được chứa ký tự NUL","year":"không được quá 9999"}}`},
	{"genre lạ, year âm, copies quá lớn", `{"isbn":"9780134190440","title":"Go","copies":1001,"year":-1,"genre":"poetry"}`, "application/json", 422, "",
		`{"error":"dữ liệu không hợp lệ","fields":{"copies":"phải từ 1 đến 1000","genre":"phải là fiction, science, history hoặc tech","year":"không được âm"}}`},
	{"ISBN trùng", `{"isbn":"9786041000001","title":"Go","copies":1}`, "application/json", 409, "", `{"error":"isbn already exists"}`},
	{"body 2 MiB", `{"isbn":"9780134190440","title":"` + strings.Repeat("a", 2<<20) + `","copies":1}`, "application/json", 413, "", `{"error":"body vượt quá 1048576 byte"}`},
	{"đối tượng thứ hai làm vượt 1 MiB", `{"isbn":"9780134190440","title":"Go","copies":1}` + strings.Repeat(" ", 1<<20), "application/json", 413, "", `{"error":"body vượt quá 1048576 byte"}`},
}

func TestCreateBook(t *testing.T) {
	for _, tc := range createBookCases {
		t.Run(tc.name, func(t *testing.T) {
			rec := postBook(t, decodeJSON, tc)
			if got := strings.TrimSpace(rec.Body.String()); got != tc.wantBody {
				t.Errorf("body = %.300s, want %s", got, tc.wantBody)
			}
		})
	}
}

// TestCreateBookWithV2 runs the same table through decodeJSONv2: messages
// may differ, statuses, Location and the store must not.
func TestCreateBookWithV2(t *testing.T) {
	for _, tc := range createBookCases {
		t.Run(tc.name, func(t *testing.T) {
			rec := postBook(t, decodeJSONv2, tc)
			t.Logf("%d %.120s", rec.Code, strings.TrimSpace(rec.Body.String()))
		})
	}
}

// postBook sends tc through an API using decode and checks the status,
// Location and how many books the store ends up with.
func postBook(t *testing.T, decode func(http.ResponseWriter, *http.Request, any) error, tc createBookCase) *httptest.ResponseRecorder {
	t.Helper()
	lib := sampleLibrary()
	api := NewAPI(lib, nil, testKeys)
	api.decode = decode
	rec := request(t, api.Routes(), "POST", "/books", tc.body, APIKeyHeader, "k-alice", "Content-Type", tc.contentType)
	if rec.Code != tc.wantStatus {
		t.Errorf("status = %d (%.200s), want %d", rec.Code, rec.Body, tc.wantStatus)
	}
	if got := rec.Header().Get("Location"); got != tc.wantLocation {
		t.Errorf("Location = %q, want %q", got, tc.wantLocation)
	}
	books, _ := lib.ListBooks(t.Context())
	if want := map[bool]int{true: 3, false: 2}[tc.wantStatus == 201]; len(books) != want {
		t.Errorf("store holds %d books, want %d", len(books), want)
	}
	return rec
}

func TestCreatedBookIsReadableAtLocation(t *testing.T) {
	h := NewAPI(sampleLibrary(), nil, testKeys).Routes()
	created := request(t, h, "POST", "/books", `{"isbn":"9780000000001","title":"Tắt đèn","copies":2}`, APIKeyHeader, "k-alice")
	if created.Code != 201 {
		t.Fatalf("POST /books = %d %s", created.Code, created.Body)
	}
	got := request(t, h, "GET", created.Header().Get("Location"), "")
	if got.Code != 200 || got.Body.String() != created.Body.String() {
		t.Errorf("GET %s = %d %s, want the created book %s", created.Header().Get("Location"), got.Code, got.Body, created.Body)
	}
}

type failingStore struct{ err error }

func (s failingStore) ListBooks(context.Context) ([]catalog.Book, error) { return nil, s.err }
func (s failingStore) GetBook(context.Context, int) (catalog.Book, error) {
	return catalog.Book{}, s.err
}
func (s failingStore) CreateBook(context.Context, catalog.Book) (catalog.Book, error) {
	return catalog.Book{}, s.err
}
func (s failingStore) Borrow(context.Context, int, int, time.Time) (catalog.Loan, error) {
	return catalog.Loan{}, s.err
}

func TestStoreFailureIsHidden(t *testing.T) {
	h := NewAPI(failingStore{errors.New("dial tcp 10.0.0.5:5432: connection refused")}, nil, testKeys).Routes()
	for _, r := range []struct{ method, target, body string }{
		{"GET", "/books", ""},
		{"GET", "/books/1", ""},
		{"POST", "/books", `{"isbn":"9780000000001","title":"Go","copies":1}`},
		{"POST", "/loans", `{"book_id":1}`},
		{"GET", "/admin/stats", ""},
		{"DELETE", "/admin/books/1", ""},
	} {
		rec := request(t, h, r.method, r.target, r.body, APIKeyHeader, "k-alice")
		if rec.Code != 500 || strings.TrimSpace(rec.Body.String()) != `{"error":"internal error"}` {
			t.Errorf("%s %s = %d %s, want 500 internal error", r.method, r.target, rec.Code, rec.Body)
		}
	}
}
func (s failingStore) Ping(context.Context) error            { return s.err }
func (s failingStore) DeleteBook(context.Context, int) error { return s.err }
func (s failingStore) ImportBooks(context.Context, []catalog.Book) (int, error) {
	return 0, s.err
}
