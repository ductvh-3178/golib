package httpapi

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ductvh-3178/golib/internal/apiclient"
	"github.com/ductvh-3178/golib/internal/catalog"
	"github.com/ductvh-3178/golib/internal/store"
)

type pingStore struct {
	*store.MemoryLibrary
	ping func(context.Context) error
}

func (s pingStore) Ping(ctx context.Context) error { return s.ping(ctx) }

func TestHealthReportsStoreDown(t *testing.T) {
	for name, ping := range map[string]func(context.Context) error{
		"từ chối kết nối": func(context.Context) error { return errors.New("connection refused") },
		"không trả lời":   func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() },
	} {
		t.Run(name, func(t *testing.T) {
			start := time.Now()
			rec := request(t, NewAPI(pingStore{sampleLibrary(), ping}, nil, testKeys).Routes(), "GET", "/health", "")
			if rec.Code != 503 || strings.TrimSpace(rec.Body.String()) != `{"db":"down","status":"degraded"}` {
				t.Errorf("got %d %s", rec.Code, rec.Body)
			}
			if d := time.Since(start); d >= apiclient.HealthTimeout {
				t.Errorf("answered after %v, too late for a client waiting %v", d, apiclient.HealthTimeout)
			}
		})
	}
}

type refusingStore struct {
	*store.MemoryLibrary
	err error
}

func (s refusingStore) DeleteBook(context.Context, int) error { return s.err }

func (s refusingStore) Borrow(context.Context, int, int, time.Time) (catalog.Loan, error) {
	return catalog.Loan{}, &catalog.LoanError{Op: "borrow", Err: s.err}
}

func TestDatabaseOnlyRefusals(t *testing.T) {
	cases := []struct {
		method, target, body string
		err                  error
		wantStatus           int
		wantBody             string
	}{
		{"POST", "/loans", `{"book_id":1}`, catalog.ErrMemberNotFound, 404, `{"error":"member not found"}`},
		{"DELETE", "/admin/books/1", "", catalog.ErrBookHasHistory, 409, `{"error":"book has past loans"}`},
	}
	for _, tc := range cases {
		h := NewAPI(refusingStore{sampleLibrary(), tc.err}, nil, testKeys).Routes()
		rec := request(t, h, tc.method, tc.target, tc.body, APIKeyHeader, "k-alice")
		if rec.Code != tc.wantStatus || strings.TrimSpace(rec.Body.String()) != tc.wantBody {
			t.Errorf("%s %s = %d %s, want %d %s", tc.method, tc.target, rec.Code, rec.Body, tc.wantStatus, tc.wantBody)
		}
	}
}
