package httpapi

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func TestCreateBook(t *testing.T) {
	cases := []struct {
		name         string
		body         string
		wantStatus   int
		wantLocation string
		wantBody     string
	}{
		{"chỉ có ISBN", `{"ISBN":"9780000000001"}`, 201, "/books/3",
			`{"id":3,"isbn":"9780000000001","title":"","genre":"fiction","copies":1,"available":1}`},
		{"đủ trường, mọi bản trên kệ", `{"isbn":"9780000000002","title":"Tắt đèn","author":"Ngô Tất Tố","year":1939,"copies":4}`, 201, "/books/3",
			`{"id":3,"isbn":"9780000000002","title":"Tắt đèn","author":"Ngô Tất Tố","year":1939,"genre":"fiction","copies":4,"available":4}`},
		{"ISBN trùng", `{"isbn":"9786041000001"}`, 409, "", `{"error":"isbn already exists"}`},
		{"ISBN 12 chữ số", `{"isbn":"978000000000"}`, 400, "", `{"error":"isbn must have 13 digits"}`},
		{"ISBN có chữ", `{"isbn":"978000000000X"}`, 400, "", `{"error":"isbn must have 13 digits"}`},
		{"thiếu ISBN", `{"title":"Không mã"}`, 400, "", `{"error":"isbn must have 13 digits"}`},
		{"copies âm", `{"isbn":"9780000000001","copies":-1}`, 400, "", `{"error":"copies must not be negative"}`},
		{"JSON hỏng", `{"isbn":`, 400, "", `{"error":"invalid JSON body"}`},
		{"thân rỗng", ``, 400, "", `{"error":"invalid JSON body"}`},
		{"trường lạ", `{"isbn":"9780000000001","available":9}`, 400, "", `{"error":"invalid JSON body"}`},
		{"sai kiểu", `{"isbn":9780000000001}`, 400, "", `{"error":"invalid JSON body"}`},
		{"thân quá 1 MiB", `{"isbn":"9780000000001","title":"` + strings.Repeat("a", maxBodyBytes) + `"}`, 400, "", `{"error":"invalid JSON body"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lib := sampleLibrary()
			rec := request(t, NewAPI(lib, nil, testKeys).Routes(), "POST", "/books", tc.body, APIKeyHeader, "k-alice")
			if rec.Code != tc.wantStatus || strings.TrimSpace(rec.Body.String()) != tc.wantBody {
				t.Errorf("got %d %s, want %d %s", rec.Code, rec.Body, tc.wantStatus, tc.wantBody)
			}
			if got := rec.Header().Get("Location"); got != tc.wantLocation {
				t.Errorf("Location = %q, want %q", got, tc.wantLocation)
			}
			books, _ := lib.ListBooks(t.Context())
			if want := map[bool]int{true: 3, false: 2}[tc.wantStatus == 201]; len(books) != want {
				t.Errorf("store holds %d books, want %d", len(books), want)
			}
		})
	}
}

func TestCreatedBookIsReadableAtLocation(t *testing.T) {
	h := NewAPI(sampleLibrary(), nil, testKeys).Routes()
	created := request(t, h, "POST", "/books", `{"isbn":"9780000000001","title":"Tắt đèn"}`, APIKeyHeader, "k-alice")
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
func (s failingStore) Borrow(context.Context, int, int) (catalog.Loan, error) {
	return catalog.Loan{}, s.err
}

func TestStoreFailureIsHidden(t *testing.T) {
	h := NewAPI(failingStore{errors.New("dial tcp 10.0.0.5:5432: connection refused")}, nil, testKeys).Routes()
	for _, r := range []struct{ method, target, body string }{
		{"GET", "/books", ""},
		{"GET", "/books/1", ""},
		{"POST", "/books", `{"isbn":"9780000000001"}`},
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
func (s failingStore) DeleteBook(context.Context, int) error { return s.err }
