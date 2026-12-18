package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCSRF(t *testing.T) {
	cases := []struct {
		name          string
		method, path  string
		fetchSite     string
		origin        string
		wantStatus    int
		wantReloadRan bool
	}{
		{"cross-site bị chặn", http.MethodPost, "/admin/reload", "cross-site", "", http.StatusForbidden, false},
		{"same-origin được phép", http.MethodPost, "/admin/reload", "same-origin", "", http.StatusOK, true},
		{"không header nào (curl, server khác)", http.MethodPost, "/admin/reload", "", "", http.StatusOK, true},
		{"cross-site từ origin tin cậy", http.MethodPost, "/admin/reload", "cross-site", TrustedAdminOrigin, http.StatusOK, true},
		{"cross-site từ origin lạ", http.MethodPost, "/admin/reload", "cross-site", "https://evil.example", http.StatusForbidden, false},
		{"same-site cũng bị chặn", http.MethodPost, "/admin/reload", "same-site", "", http.StatusForbidden, false},
		{"trình duyệt cũ: chỉ Origin lạ", http.MethodPost, "/admin/reload", "", "https://evil.example", http.StatusForbidden, false},
		{"trình duyệt cũ: Origin null", http.MethodPost, "/admin/reload", "", "null", http.StatusForbidden, false},
		{"trình duyệt cũ: Origin trùng Host", http.MethodPost, "/admin/reload", "", "http://example.com", http.StatusOK, true},
		{"GET cross-site vẫn đọc được", http.MethodGet, "/books", "cross-site", "https://evil.example", http.StatusOK, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ran := false
			h := NewHandler(sampleStore(), func() (int, error) { ran = true; return 2, nil })
			req := httptest.NewRequest(tc.method, tc.path, nil)
			if tc.fetchSite != "" {
				req.Header.Set("Sec-Fetch-Site", tc.fetchSite)
			}
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			t.Logf("%s %s Sec-Fetch-Site=%q Origin=%q → %d", tc.method, tc.path, tc.fetchSite, tc.origin, rec.Code)
			if rec.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if ran != tc.wantReloadRan {
				t.Errorf("reload ran = %v, want %v", ran, tc.wantReloadRan)
			}
		})
	}
}

func TestReloadResponses(t *testing.T) {
	cases := []struct {
		name       string
		reload     ReloadFunc
		wantStatus int
		wantBody   string
	}{
		{"thành công", func() (int, error) { return 5, nil }, http.StatusOK, `{"books":5}` + "\n"},
		{"lỗi không lộ chi tiết", func() (int, error) { return 0, errors.New("open /srv/secret/books.csv: permission denied") },
			http.StatusInternalServerError, `{"error":"không nạp lại được catalog"}` + "\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := serve(t, NewHandler(sampleStore(), tc.reload), http.MethodPost, "/admin/reload")
			if rec.Code != tc.wantStatus || rec.Body.String() != tc.wantBody {
				t.Errorf("got %d %q, want %d %q", rec.Code, rec.Body.String(), tc.wantStatus, tc.wantBody)
			}
		})
	}
	if rec := serve(t, NewHandler(sampleStore(), func() (int, error) { return 0, nil }), http.MethodGet, "/admin/reload"); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /admin/reload = %d, want 405", rec.Code)
	}
	if rec := serve(t, NewHandler(sampleStore(), nil), http.MethodPost, "/admin/reload"); rec.Code != http.StatusNotFound {
		t.Errorf("POST /admin/reload without reload = %d, want 404", rec.Code)
	}
}
