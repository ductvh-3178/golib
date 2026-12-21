package httpapi

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func TestDateJSON(t *testing.T) {
	got, err := json.Marshal(Date{time.Date(2026, 10, 21, 17, 30, 0, 0, time.UTC)})
	if err != nil || string(got) != `"2026-10-22"` {
		t.Errorf("Marshal = %s, %v; want the Vietnam day \"2026-10-22\"", got, err)
	}

	var l LoanJSON
	if err := json.Unmarshal([]byte(`{"due_at":"2026-10-22"}`), &l); err != nil || !l.DueAt.Equal(time.Date(2026, 10, 22, 0, 0, 0, 0, catalog.VN)) {
		t.Errorf("Unmarshal 2026-10-22 = %v, %v; want midnight in Vietnam", l.DueAt, err)
	}
	for _, bad := range []string{`"22/10/2026"`, `"2026-13-01"`, `"2026-10-22T00:00:00Z"`, `""`, `20261022`} {
		var l LoanJSON
		err := json.Unmarshal([]byte(`{"due_at":`+bad+`}`), &l)
		t.Logf("due_at %s → %v", bad, err)
		if err == nil || !strings.Contains(err.Error(), "YYYY-MM-DD") {
			t.Errorf("Unmarshal due_at %s err = %v, want it to mention YYYY-MM-DD", bad, err)
		}
	}
	l = LoanJSON{DueAt: Date{time.Date(2026, 1, 1, 0, 0, 0, 0, catalog.VN)}}
	if err := json.Unmarshal([]byte(`{"due_at":null}`), &l); err != nil || l.DueAt.Year() != 2026 {
		t.Errorf("null due_at = %v, %v; want it unchanged", l.DueAt, err)
	}
}

func TestEvents(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{"trả phiếu", `{"type":"loan.returned","data":{"loan_id":42}}`, 200, `{"result":"trả phiếu 42"}`},
		{"trả phiếu có ngày", `{"type":"loan.returned","data":{"loan_id":42,"returned_on":"2026-10-22"}}`, 200, `{"result":"trả phiếu 42 ngày 2026-10-22"}`},
		{"tạo sách", `{"type":"book.created","data":{"isbn":"9780134190440","title":" Go ","copies":1}}`, 200, `{"result":"tạo sách \"Go\""}`},
		{"event lạ", `{"type":"x","data":{}}`, 422, `{"error":"loại event lạ: \"x\""}`},
		{"thiếu type", `{"data":{}}`, 422, `{"error":"loại event lạ: \"\""}`},
		{"ngày sai định dạng", `{"type":"loan.returned","data":{"loan_id":42,"returned_on":"22/10/2026"}}`, 422, `{"error":"ngày \"22/10/2026\" không đúng dạng YYYY-MM-DD"}`},
		{"loan_id thiếu", `{"type":"loan.returned","data":{}}`, 422, `{"error":"dữ liệu không hợp lệ","fields":{"loan_id":"phải là số nguyên dương"}}`},
		{"loan_id sai kiểu", `{"type":"loan.returned","data":{"loan_id":"42"}}`, 422, `{"error":"data: trường \"loan_id\" phải là int"}`},
		{"data có khoá lạ", `{"type":"loan.returned","data":{"loan_id":42,"book_id":1}}`, 422, `{"error":"data: unknown field \"book_id\""}`},
		{"thiếu data", `{"type":"loan.returned"}`, 422, `{"error":"thiếu data"}`},
		{"data null", `{"type":"loan.returned","data":null}`, 422, `{"error":"thiếu data"}`},
		{"sách không hợp lệ", `{"type":"book.created","data":{"isbn":"1","title":"","copies":0}}`, 422,
			`{"error":"dữ liệu không hợp lệ","fields":{"copies":"phải từ 1 đến 1000","isbn":"phải gồm đúng 13 chữ số","title":"không được để trống"}}`},
		{"phong bì có khoá lạ", `{"type":"loan.returned","data":{"loan_id":42},"id":1}`, 400, `{"error":"unknown field \"id\""}`},
		{"phong bì sai cú pháp", `{"type":"x",}`, 400, `{"error":"JSON sai cú pháp ở byte 13"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api, _ := newTestAPI(t)
			rec := request(t, api.Handler(), "POST", "/events", tc.body)
			if rec.Code != tc.wantStatus || strings.TrimSpace(rec.Body.String()) != tc.wantBody {
				t.Errorf("got %d %s, want %d %s", rec.Code, rec.Body, tc.wantStatus, tc.wantBody)
			}
			books, _ := api.store.ListBooks(t.Context())
			if len(books) != 2 {
				t.Errorf("an event changed the store: %d books, want 2", len(books))
			}
		})
	}
	api, _ := newTestAPI(t)
	if rec := request(t, api.Handler(), "POST", "/events", `{"type":"loan.returned","data":{"loan_id":42}}`, "Content-Type", "text/plain"); rec.Code != 415 {
		t.Errorf("text/plain event = %d, want 415", rec.Code)
	}
}
