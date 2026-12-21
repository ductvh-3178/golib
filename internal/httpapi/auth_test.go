package httpapi

import (
	"context"
	"maps"
	"net/http"
	"strings"
	"testing"
)

func TestRequireKey(t *testing.T) {
	cases := []struct {
		name         string
		method, path string
		body         string
		key          string
		wantStatus   int
	}{
		{"POST /loans không key", "POST", "/loans", `{"book_id":1}`, "", 401},
		{"POST /loans key sai", "POST", "/loans", `{"book_id":1}`, "k-mallory", 401},
		{"POST /loans key thiếu một ký tự", "POST", "/loans", `{"book_id":1}`, "k-alic", 401},
		{"POST /loans key thừa một ký tự", "POST", "/loans", `{"book_id":1}`, "k-alice2", 401},
		{"POST /loans key sai hoa thường", "POST", "/loans", `{"book_id":1}`, "K-ALICE", 401},
		{"POST /loans key đúng", "POST", "/loans", `{"book_id":1}`, "k-alice", 201},
		{"POST /books không key", "POST", "/books", `{"isbn":"9780000000001","title":"Go","copies":1}`, "", 401},
		{"POST /books key đúng", "POST", "/books", `{"isbn":"9780000000001","title":"Go","copies":1}`, "k-bob", 201},
		{"GET /books không cần key", "GET", "/books", "", "", 200},
		{"GET /books/1 không cần key", "GET", "/books/1", "", "", 200},
		{"GET /health không cần key", "GET", "/health", "", "", 200},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lib := sampleLibrary()
			var headers []string
			if tc.key != "" {
				headers = []string{APIKeyHeader, tc.key}
			}
			rec := request(t, NewAPI(lib, nil, testKeys).Handler(), tc.method, tc.path, tc.body, headers...)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d %s, want %d", rec.Code, rec.Body, tc.wantStatus)
			}
			if tc.wantStatus != http.StatusUnauthorized {
				return
			}
			if got := strings.TrimSpace(rec.Body.String()); got != `{"error":"missing or invalid API key"}` {
				t.Errorf("body = %s", got)
			}
			if got := rec.Header().Get("WWW-Authenticate"); got != `APIKey header="X-API-Key"` {
				t.Errorf("WWW-Authenticate = %q", got)
			}
			books, _ := lib.ListBooks(t.Context())
			if b, _ := lib.GetBook(t.Context(), 1); len(books) != 2 || b.Available != 2 {
				t.Errorf("a refused request changed the store: %d books, book 1 available %d", len(books), b.Available)
			}
		})
	}
}

func TestRequireKeyWithoutKeysRefusesEveryone(t *testing.T) {
	h := NewAPI(sampleLibrary(), nil, nil).Routes()
	for _, key := range []string{"", "k-alice"} {
		if rec := request(t, h, "POST", "/loans", `{"book_id":1}`, APIKeyHeader, key); rec.Code != 401 {
			t.Errorf("key %q = %d, want 401", key, rec.Code)
		}
	}
}

func TestNewAPIIgnoresInvalidKeyEntries(t *testing.T) {
	h := NewAPI(sampleLibrary(), nil, map[string]int{"": 1, "k-zero": 0, "k-neg": -1, "k-alice": 1}).Routes()
	for _, key := range []string{"", "k-zero", "k-neg"} {
		if rec := request(t, h, "POST", "/loans", `{"book_id":1}`, APIKeyHeader, key); rec.Code != 401 {
			t.Errorf("key %q = %d, want 401", key, rec.Code)
		}
	}
	if rec := request(t, h, "POST", "/loans", `{"book_id":1}`, APIKeyHeader, "k-alice"); rec.Code != 201 {
		t.Errorf("valid key next to invalid ones = %d, want 201", rec.Code)
	}
}

func TestCreateLoanWithoutMemberInContext(t *testing.T) {
	lib := sampleLibrary()
	rec := request(t, http.HandlerFunc(NewAPI(lib, nil, testKeys).createLoan), "POST", "/loans", `{"book_id":1}`)
	if rec.Code != 401 || rec.Header().Get("WWW-Authenticate") == "" {
		t.Errorf("createLoan without a member = %d %q, want 401 with WWW-Authenticate", rec.Code, rec.Header().Get("WWW-Authenticate"))
	}
	if b, _ := lib.GetBook(t.Context(), 1); b.Available != 2 {
		t.Errorf("a loan was recorded without a member: available %d, want 2", b.Available)
	}
}

func TestNewAPICopiesKeys(t *testing.T) {
	keys := maps.Clone(testKeys)
	h := NewAPI(sampleLibrary(), nil, keys).Routes()
	delete(keys, "k-alice")
	keys["k-eve"] = 1
	if rec := request(t, h, "POST", "/loans", `{"book_id":1}`, APIKeyHeader, "k-alice"); rec.Code != 201 {
		t.Errorf("k-alice after the caller's map changed = %d, want 201", rec.Code)
	}
	if rec := request(t, h, "POST", "/loans", `{"book_id":1}`, APIKeyHeader, "k-eve"); rec.Code != 401 {
		t.Errorf("k-eve added to the caller's map = %d, want 401", rec.Code)
	}
}

func TestMemberID(t *testing.T) {
	if id, ok := MemberID(context.Background()); ok || id != 0 {
		t.Errorf("MemberID(empty ctx) = %d, %v; want 0, false", id, ok)
	}
	if _, ok := MemberID(context.WithValue(context.Background(), "member", 1)); ok {
		t.Error("MemberID read a value stored under a plain string key")
	}
}

func TestParseAPIKeys(t *testing.T) {
	cases := []struct {
		in      string
		want    map[string]int
		wantErr string
	}{
		{"k-alice=1,k-bob=2", map[string]int{"k-alice": 1, "k-bob": 2}, ""},
		{" k-alice = 1 , k-bob=2 ", map[string]int{"k-alice": 1, "k-bob": 2}, ""},
		{"", nil, "want key=memberID"},
		{"k-alice=1,", nil, "want key=memberID"},
		{"k-alice", nil, "want key=memberID"},
		{"=1", nil, "want key=memberID"},
		{"k-alice=0", nil, "positive integer"},
		{"k-alice=x", nil, "positive integer"},
		{"k-alice=", nil, "positive integer"},
		{"k-alice=1,k-alice=2", nil, "entry 2: key listed twice"},
		{"k-alice=1,k-bob", nil, "entry 2: want key=memberID"},
	}
	for _, tc := range cases {
		got, err := ParseAPIKeys(tc.in)
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("ParseAPIKeys(%q) err = %v, want it to mention %q", tc.in, err, tc.wantErr)
			}
			if err != nil && (strings.Contains(err.Error(), "k-alice") || strings.Contains(err.Error(), "k-bob")) {
				t.Errorf("ParseAPIKeys(%q) err %q leaks a key", tc.in, err)
			}
			continue
		}
		if err != nil || !maps.Equal(got, tc.want) {
			t.Errorf("ParseAPIKeys(%q) = %v, %v; want %v", tc.in, got, err, tc.want)
		}
	}
}
