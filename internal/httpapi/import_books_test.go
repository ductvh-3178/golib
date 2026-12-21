package httpapi

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// booksArray is a JSON array of n valid books with ISBNs 978 followed by
// the book's number from first in 10 digits.
func booksArray(first, n int) []byte {
	var buf bytes.Buffer
	buf.WriteString("[")
	for i := first; i < first+n; i++ {
		if i > first {
			buf.WriteString(",\n")
		}
		fmt.Fprintf(&buf, `{"isbn":"978%010d","title":"Sách số %d","author":"Tô Hoài","year":2000,"genre":"tech","copies":2}`, i, i)
	}
	buf.WriteString("]")
	return buf.Bytes()
}

const importKey = "k-alice"

func TestImport(t *testing.T) {
	valid := `{"isbn":"9780000000001","title":"A","copies":1}`
	cases := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
		wantBooks  int
	}{
		{"ba sách", string(booksArray(1, 3)), 200, `{"imported":3}`, 5},
		{"mảng rỗng", `[]`, 200, `{"imported":0}`, 2},
		{"phần tử thứ hai có khoá lạ", `[` + valid + `,{"id":"x"}]`, 400, `{"error":"phần tử 1: unknown field \"id\""}`, 2},
		{"phần tử thứ ba sai quy tắc", `[` + valid + `,{"isbn":"9780000000002","title":"B","copies":1},{"isbn":"1","title":"","copies":1}]`, 422,
			`{"error":"phần tử 2: dữ liệu không hợp lệ","fields":{"isbn":"phải gồm đúng 13 chữ số","title":"không được để trống"}}`, 2},
		{"phần tử sai kiểu", `[{"isbn":1}]`, 400, `{"error":"phần tử 0: trường \"isbn\" phải là string"}`, 2},
		{"phần tử sai cú pháp", `[` + valid + `,{"isbn":}]`, 400, `{"error":"phần tử 1: JSON sai cú pháp ở byte 58"}`, 2},
		{"trùng ISBN có sẵn", `[{"isbn":"9786041000001","title":"A","copies":1}]`, 409, `{"error":"phần tử 0: isbn already exists"}`, 2},
		{"trùng ISBN trong lô", `[` + valid + `,` + valid + `]`, 409, `{"error":"phần tử 1: isbn already exists"}`, 2},
		{"không phải mảng", `{"isbn":"9780000000001"}`, 400, `{"error":"body phải là một mảng JSON"}`, 2},
		{"body chỉ có khoảng trắng", ` `, 400, `{"error":"body phải là một mảng JSON"}`, 2},
		{"hết dữ liệu giữa mảng", `[` + valid, 400, `{"error":"phần tử 1: JSON sai cú pháp ở byte 48"}`, 2},
		{"đóng mảng bằng }", `[` + valid + `}`, 400, `{"error":"mảng JSON chưa đóng"}`, 2},
		{"dữ liệu thừa sau mảng", `[]{}`, 400, `{"error":"body chỉ được chứa một mảng JSON"}`, 2},
		{"quá 50 MiB", `[` + valid + `,` + strings.Repeat(" ", maxImportBytes) + valid + `]`, 413, `{"error":"body vượt quá 52428800 byte"}`, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api, _ := newTestAPI(t)
			rec := request(t, api.Handler(), "POST", "/books/import", tc.body, APIKeyHeader, importKey)
			if rec.Code != tc.wantStatus || strings.TrimSpace(rec.Body.String()) != tc.wantBody {
				t.Errorf("got %d %.300s, want %d %s", rec.Code, rec.Body, tc.wantStatus, tc.wantBody)
			}
			if books, _ := api.store.ListBooks(t.Context()); len(books) != tc.wantBooks {
				t.Errorf("store holds %d books, want %d: a failed import must add nothing", len(books), tc.wantBooks)
			}
		})
	}
}

func TestImportNeedsKeyAndJSON(t *testing.T) {
	api, _ := newTestAPI(t)
	if rec := request(t, api.Handler(), "POST", "/books/import", `[]`); rec.Code != 401 {
		t.Errorf("no key = %d, want 401", rec.Code)
	}
	if rec := request(t, api.Handler(), "POST", "/books/import", `[]`, APIKeyHeader, importKey, "Content-Type", "text/plain"); rec.Code != 415 {
		t.Errorf("text/plain = %d, want 415", rec.Code)
	}
}

func TestImport100k(t *testing.T) {
	const n = 100_000
	for _, router := range []string{"std", "chi"} {
		t.Run(router, func(t *testing.T) {
			api, _ := newTestAPI(t)
			h := api.Handler()
			if router == "chi" {
				h = api.ChiHandler()
			}
			rec := request(t, h, "POST", "/books/import", string(booksArray(1, n)), APIKeyHeader, importKey)
			if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"imported":100000}` {
				t.Fatalf("got %d %s", rec.Code, rec.Body)
			}
			if rec := request(t, h, "GET", "/books/100002", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"isbn":"9780000100000"`) {
				t.Errorf("last imported book = %d %s", rec.Code, rec.Body)
			}
		})
	}
}

func BenchmarkImport(b *testing.B) {
	for _, n := range []int{1_000, 100_000} {
		body := booksArray(1, n)
		b.Run(fmt.Sprintf("%d_sách", n), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(body)))
			for b.Loop() {
				books, err := readBookArray(bytes.NewReader(body))
				if err != nil || len(books) != n {
					b.Fatalf("read %d books, %v", len(books), err)
				}
			}
		})
	}
}
