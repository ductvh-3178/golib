package httpapi

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func TestCreateLoanForKeyOwner(t *testing.T) {
	h := NewAPI(sampleLibrary(), nil, testKeys).Routes()
	for _, tc := range []struct {
		key        string
		wantMember int
	}{{"k-alice", 1}, {"k-bob", 2}} {
		rec := request(t, h, "POST", "/loans", `{"book_id":1}`, APIKeyHeader, tc.key)
		if rec.Code != 201 {
			t.Fatalf("%s: status = %d %s, want 201", tc.key, rec.Code, rec.Body)
		}
		loan := decodeBody[catalog.Loan](t, rec)
		if loan.BookID != 1 || loan.MemberID != tc.wantMember || loan.ReturnedAt != nil {
			t.Errorf("%s: loan = %+v, want member %d", tc.key, loan, tc.wantMember)
		}
		if want := `"MemberID":` + strconv.Itoa(tc.wantMember); !strings.Contains(rec.Body.String(), want) {
			t.Errorf("body %s lacks %s", rec.Body, want)
		}
		if want := catalog.DueDate(loan.BorrowedAt); !loan.DueAt.Equal(want) || time.Since(loan.BorrowedAt) > time.Minute {
			t.Errorf("BorrowedAt %v DueAt %v, want now and %v", loan.BorrowedAt, loan.DueAt, want)
		}
	}
	if book := decodeBody[catalog.Book](t, request(t, h, "GET", "/books/1", "")); book.Available != 0 {
		t.Errorf("book 1 available = %d after two loans, want 0", book.Available)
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
