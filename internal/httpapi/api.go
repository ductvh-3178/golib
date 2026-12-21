// Package httpapi serves the GoLib catalog and loans as a JSON HTTP API.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/ductvh-3178/golib/internal/catalog"
)

// TrustedAdminOrigin may send state-changing requests cross-origin.
const TrustedAdminOrigin = "https://admin.golib.example"

// Store is what the API needs from storage. It reports a missing book as
// catalog.ErrNotFound, a taken ISBN as catalog.ErrDuplicateISBN and a refused
// loan as catalog.ErrNoCopies or catalog.ErrLimitReached.
type Store interface {
	ListBooks(ctx context.Context) ([]catalog.Book, error)
	GetBook(ctx context.Context, id int) (catalog.Book, error)
	CreateBook(ctx context.Context, b catalog.Book) (catalog.Book, error)
	Borrow(ctx context.Context, bookID, memberID int) (catalog.Loan, error)
}

type API struct {
	store  Store
	logger *slog.Logger
}

// NewAPI serves s. A nil logger means slog.Default().
func NewAPI(s Store, logger *slog.Logger) *API {
	if logger == nil {
		logger = slog.Default()
	}
	return &API{store: s, logger: logger}
}

// Routes registers every endpoint. Method patterns make the mux answer other
// methods with 405 and an Allow header, and unknown paths with 404.
func (a *API) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", a.health)
	mux.HandleFunc("GET /books", a.listBooks)
	mux.HandleFunc("GET /books/{id}", a.getBook)
	mux.HandleFunc("POST /books", a.createBook)
	mux.HandleFunc("POST /loans", a.createLoan)
	mux.HandleFunc("GET /debug/panic", func(http.ResponseWriter, *http.Request) { panic("boom") })
	return mux
}

// Handler is Routes with every request logged, panics turned into 500 and
// cross-origin protection.
func (a *API) Handler() http.Handler {
	return Chain(a.Routes(), a.logging, a.recoverer, crossOriginProtection)
}

// crossOriginProtection stops a browser on another site from sending non-safe
// requests. GET, HEAD and OPTIONS always pass.
func crossOriginProtection(next http.Handler) http.Handler {
	cop := http.NewCrossOriginProtection()
	if err := cop.AddTrustedOrigin(TrustedAdminOrigin); err != nil {
		panic(err)
	}
	return cop.Handler(next)
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
