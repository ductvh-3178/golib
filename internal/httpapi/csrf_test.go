package httpapi

import (
	"net/http"
	"testing"
)

func TestCSRF(t *testing.T) {
	cases := []struct {
		name         string
		method, path string
		fetchSite    string
		origin       string
		wantStatus   int
	}{
		{"cross-site bị chặn", "POST", "/books", "cross-site", "", http.StatusForbidden},
		{"same-origin được phép", "POST", "/books", "same-origin", "", http.StatusCreated},
		{"không header nào (curl, server khác)", "POST", "/books", "", "", http.StatusCreated},
		{"cross-site từ origin tin cậy", "POST", "/books", "cross-site", TrustedAdminOrigin, http.StatusCreated},
		{"cross-site từ origin lạ", "POST", "/books", "cross-site", "https://evil.example", http.StatusForbidden},
		{"same-site cũng bị chặn", "POST", "/books", "same-site", "", http.StatusForbidden},
		{"trình duyệt cũ: chỉ Origin lạ", "POST", "/books", "", "https://evil.example", http.StatusForbidden},
		{"trình duyệt cũ: Origin null", "POST", "/books", "", "null", http.StatusForbidden},
		{"trình duyệt cũ: Origin trùng Host", "POST", "/books", "", "http://example.com", http.StatusCreated},
		{"POST /loans cross-site bị chặn", "POST", "/loans", "cross-site", "", http.StatusForbidden},
		{"GET cross-site vẫn đọc được", "GET", "/books", "cross-site", "https://evil.example", http.StatusOK},
	}
	bodies := map[string]string{"/books": `{"isbn":"9780000000001","title":"Go","copies":1}`, "/loans": `{"book_id":1}`}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lib := sampleLibrary()
			headers := []string{APIKeyHeader, "k-alice"}
			if tc.fetchSite != "" {
				headers = append(headers, "Sec-Fetch-Site", tc.fetchSite)
			}
			if tc.origin != "" {
				headers = append(headers, "Origin", tc.origin)
			}
			rec := request(t, NewAPI(lib, nil, testKeys).Handler(), tc.method, tc.path, bodies[tc.path], headers...)
			t.Logf("%s %s Sec-Fetch-Site=%q Origin=%q → %d", tc.method, tc.path, tc.fetchSite, tc.origin, rec.Code)
			if rec.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			books, _ := lib.ListBooks(t.Context())
			if book, _ := lib.GetBook(t.Context(), 1); rec.Code == http.StatusForbidden && (len(books) != 2 || book.Available != 2) {
				t.Errorf("a blocked request changed the store: %d books, book 1 available %d", len(books), book.Available)
			}
		})
	}
}
