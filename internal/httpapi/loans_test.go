package httpapi

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func TestCreateLoanForKeyOwner(t *testing.T) {
	api := NewAPI(sampleLibrary(), nil, testKeys)
	at := time.Date(2026, 10, 8, 9, 30, 0, 0, catalog.VN)
	api.now = func() time.Time { return at }
	h := api.Routes()
	for i, tc := range []struct {
		key        string
		wantMember int
	}{{"k-alice", 1}, {"k-bob", 2}} {
		rec := request(t, h, "POST", "/loans", `{"book_id":1}`, APIKeyHeader, tc.key)
		want := `{"id":` + strconv.Itoa(i+1) + `,"book_id":1,"member_id":` + strconv.Itoa(tc.wantMember) +
			`,"borrowed_at":"2026-10-08T09:30:00+07:00","due_at":"2026-10-22"}`
		if rec.Code != 201 || strings.TrimSpace(rec.Body.String()) != want {
			t.Errorf("%s: got %d %s, want 201 %s", tc.key, rec.Code, rec.Body, want)
		}
	}
	if book := decodeBody[catalog.Book](t, request(t, h, "GET", "/books/1", "")); book.Available != 0 {
		t.Errorf("book 1 available = %d after two loans, want 0", book.Available)
	}
}

func TestLoanDueDate(t *testing.T) {
	cases := []struct {
		name     string
		borrowed time.Time
		want     string
	}{
		{"mượn sáng 08/10", time.Date(2026, 10, 8, 9, 30, 0, 0, catalog.VN), `"due_at":"2026-10-22"`},
		{"mượn 23:59 ngày 08/10 vẫn tính ngày 08", time.Date(2026, 10, 8, 23, 59, 0, 0, catalog.VN), `"due_at":"2026-10-22"`},
		{"17:30 UTC ngày 07/10 đã là 08/10 ở Việt Nam", time.Date(2026, 10, 7, 17, 30, 0, 0, time.UTC), `"borrowed_at":"2026-10-08T00:30:00+07:00","due_at":"2026-10-22"`},
		{"qua tháng và năm", time.Date(2026, 12, 21, 8, 0, 0, 0, catalog.VN), `"due_at":"2027-01-04"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api := NewAPI(sampleLibrary(), nil, testKeys)
			api.now = func() time.Time { return tc.borrowed }
			rec := request(t, api.Routes(), "POST", "/loans", `{"book_id":1}`, APIKeyHeader, "k-alice")
			t.Logf("%s", strings.TrimSpace(rec.Body.String()))
			if rec.Code != 201 || !strings.Contains(rec.Body.String(), tc.want) {
				t.Errorf("got %d %s, want 201 with %s", rec.Code, rec.Body, tc.want)
			}
		})
	}
}

func TestCreateLoanRejects(t *testing.T) {
	cases := []struct {
		name, body string
		wantStatus int
		wantBody   string
	}{
		{"sách không có", `{"book_id":99}`, 404, `{"error":"book not found"}`},
		{"sách hết bản", `{"book_id":2}`, 409, `{"error":"no copies available"}`},
		{"thiếu book_id", `{}`, 422, `{"error":"dữ liệu không hợp lệ","fields":{"book_id":"phải là số nguyên dương"}}`},
		{"book_id âm", `{"book_id":-1}`, 422, `{"error":"dữ liệu không hợp lệ","fields":{"book_id":"phải là số nguyên dương"}}`},
		{"không được mượn hộ người khác", `{"book_id":1,"member_id":2}`, 400, `{"error":"unknown field \"member_id\""}`},
		{"không phải đối tượng", `[1]`, 400, `{"error":"body phải là một đối tượng JSON"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lib := sampleLibrary()
			rec := request(t, NewAPI(lib, nil, testKeys).Routes(), "POST", "/loans", tc.body, APIKeyHeader, "k-alice")
			if rec.Code != tc.wantStatus || strings.TrimSpace(rec.Body.String()) != tc.wantBody {
				t.Errorf("got %d %s, want %d %s", rec.Code, rec.Body, tc.wantStatus, tc.wantBody)
			}
			if b, _ := lib.GetBook(t.Context(), 1); b.Available != 2 {
				t.Errorf("a rejected loan changed book 1: available %d, want 2", b.Available)
			}
		})
	}
}

func TestLoanLimit(t *testing.T) {
	lib := store3Copies()
	h := NewAPI(lib, nil, testKeys).Routes()
	for _, id := range []string{"1", "2", "3"} {
		if rec := request(t, h, "POST", "/loans", `{"book_id":`+id+`}`, APIKeyHeader, "k-alice"); rec.Code != 201 {
			t.Fatalf("loan of book %s = %d %s, want 201", id, rec.Code, rec.Body)
		}
	}
	rec := request(t, h, "POST", "/loans", `{"book_id":1}`, APIKeyHeader, "k-alice")
	if rec.Code != 409 || strings.TrimSpace(rec.Body.String()) != `{"error":"loan limit reached"}` {
		t.Errorf("4th loan = %d %s, want 409 loan limit reached", rec.Code, rec.Body)
	}
	if b, _ := lib.GetBook(t.Context(), 1); b.Available != 2 {
		t.Errorf("refused loan took a copy: available %d, want 2", b.Available)
	}
	if rec := request(t, h, "POST", "/loans", `{"book_id":1}`, APIKeyHeader, "k-bob"); rec.Code != 201 {
		t.Errorf("bob's first loan = %d %s, want 201: the limit is per member", rec.Code, rec.Body)
	}
}
