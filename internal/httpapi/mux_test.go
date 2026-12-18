package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := serve(t, NewMux(sampleStore()), http.MethodGet, "/health")
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
	if got := rec.Body.String(); got != `{"status":"ok"}`+"\n" {
		t.Errorf("body = %q", got)
	}
}

func TestBooksOverNetwork(t *testing.T) {
	srv := httptest.NewServer(NewMux(sampleStore()))
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/books")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %s", resp.Status)
	}
	var books []bookJSON
	if err := json.NewDecoder(resp.Body).Decode(&books); err != nil {
		t.Fatal(err)
	}
	if len(books) != 2 || books[0].Title != "Dế Mèn phiêu lưu ký" || books[1].Available != 0 {
		t.Errorf("books = %+v", books)
	}
}
