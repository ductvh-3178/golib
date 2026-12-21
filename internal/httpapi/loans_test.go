package httpapi

import (
	"strings"
	"testing"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func TestCreateLoan(t *testing.T) {
	h := NewAPI(sampleLibrary(), nil).Routes()
	rec := request(t, h, "POST", "/loans", `{"book_id":1,"member_id":7}`)
	if rec.Code != 201 {
		t.Fatalf("status = %d %s, want 201", rec.Code, rec.Body)
	}
	loan := decodeBody[catalog.Loan](t, rec)
	if loan.ID != 1 || loan.BookID != 1 || loan.MemberID != 7 || loan.ReturnedAt != nil {
		t.Errorf("loan = %+v", loan)
	}
	if !strings.Contains(rec.Body.String(), `"MemberID":7`) {
		t.Errorf("body %s lacks \"MemberID\":7", rec.Body)
	}
	if want := catalog.DueDate(loan.BorrowedAt); !loan.DueAt.Equal(want) || time.Since(loan.BorrowedAt) > time.Minute {
		t.Errorf("BorrowedAt %v DueAt %v, want now and %v", loan.BorrowedAt, loan.DueAt, want)
	}
	if book := decodeBody[bookJSON](t, request(t, h, "GET", "/books/1", "")); book.Available != 1 {
		t.Errorf("book 1 available = %d after the loan, want 1", book.Available)
	}
}

func TestCreateLoanRejects(t *testing.T) {
	cases := []struct {
		name, body string
		wantStatus int
		wantBody   string
	}{
		{"sách không có", `{"book_id":99,"member_id":1}`, 404, `{"error":"book not found"}`},
		{"thiếu book_id", `{"member_id":1}`, 400, `{"error":"book_id and member_id must be positive integers"}`},
		{"thiếu member_id", `{"book_id":1}`, 400, `{"error":"book_id and member_id must be positive integers"}`},
		{"book_id âm", `{"book_id":-1,"member_id":1}`, 400, `{"error":"book_id and member_id must be positive integers"}`},
		{"JSON hỏng", `[1]`, 400, `{"error":"invalid JSON body"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := request(t, NewAPI(sampleLibrary(), nil).Routes(), "POST", "/loans", tc.body)
			if rec.Code != tc.wantStatus || strings.TrimSpace(rec.Body.String()) != tc.wantBody {
				t.Errorf("got %d %s, want %d %s", rec.Code, rec.Body, tc.wantStatus, tc.wantBody)
			}
		})
	}
}
