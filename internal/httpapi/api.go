// Package httpapi serves the GoLib catalog and loans as a JSON HTTP API.
package httpapi

import (
	"context"
	"crypto/sha256"
	"log/slog"
	"net/http"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

// TrustedAdminOrigin may send state-changing requests cross-origin.
const TrustedAdminOrigin = "https://admin.golib.example"

// Store is what the API needs from storage. It reports a missing book as
// catalog.ErrNotFound, a taken ISBN as catalog.ErrDuplicateISBN, a refused
// loan as catalog.ErrNoCopies or catalog.ErrLimitReached and a book that
// cannot be deleted as catalog.ErrBookOnLoan or catalog.ErrBookHasHistory. A
// store that knows its members reports a missing one as
// catalog.ErrMemberNotFound. Ping fails when storage is down. ImportBooks adds a whole
// batch or nothing, naming a bad book with a *catalog.IndexError.
type Store interface {
	Ping(ctx context.Context) error
	ListBooks(ctx context.Context) ([]catalog.Book, error)
	GetBook(ctx context.Context, id int) (catalog.Book, error)
	CreateBook(ctx context.Context, b catalog.Book) (catalog.Book, error)
	Borrow(ctx context.Context, bookID, memberID int, at time.Time) (catalog.Loan, error)
	DeleteBook(ctx context.Context, id int) error
	ImportBooks(ctx context.Context, books []catalog.Book) (int, error)
}

// healthPingTimeout stays under apiclient.HealthTimeout so a client gets the
// 503 instead of timing out itself.
const healthPingTimeout = time.Second

type API struct {
	store  Store
	logger *slog.Logger
	keys   map[[sha256.Size]byte]int
	now    func() time.Time
	decode func(w http.ResponseWriter, r *http.Request, dst any) error
}

// NewAPI serves s. keys maps each API key to the member it identifies; an
// empty key or a member ID below 1 is ignored, and with no keys every route
// that needs one answers 401. A nil logger means slog.Default().
func NewAPI(s Store, logger *slog.Logger, keys map[string]int) *API {
	if logger == nil {
		logger = slog.Default()
	}
	digests := make(map[[sha256.Size]byte]int, len(keys))
	for key, member := range keys {
		if key != "" && member >= 1 {
			digests[sha256.Sum256([]byte(key))] = member
		}
	}
	return &API{store: s, logger: logger, keys: digests, now: time.Now, decode: decodeJSON}
}

// Routes registers every endpoint; changing books or loans and everything
// under /admin/ needs an API key.
// Method patterns make the mux answer other methods with 405 and an Allow
// header, and unknown paths with 404.
func (a *API) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", a.health)
	mux.HandleFunc("GET /books", a.listBooks)
	mux.HandleFunc("GET /books/{id}", a.getBook)
	mux.Handle("POST /books", a.requireKey(http.HandlerFunc(a.createBook)))
	mux.Handle("POST /books/import", a.requireKey(http.HandlerFunc(a.importBooks)))
	mux.Handle("DELETE /books/{id}", a.requireKey(http.HandlerFunc(a.deleteBook)))
	mux.Handle("POST /loans", a.requireKey(http.HandlerFunc(a.createLoan)))
	mux.HandleFunc("POST /events", a.handleEvent)
	mux.HandleFunc("GET /debug/panic", debugPanic)
	mux.Handle("/admin/", http.StripPrefix("/admin", a.requireKey(a.adminRoutes())))
	return mux
}

// Handler is Routes with every request logged, panics turned into 500 and
// cross-origin protection.
func (a *API) Handler() http.Handler { return a.withMiddleware(a.Routes()) }

// AdminHandler serves the admin routes at the root, behind the API key and
// the same middleware, for a server of their own.
func (a *API) AdminHandler() http.Handler {
	return a.withMiddleware(a.requireKey(a.adminRoutes()))
}

func (a *API) withMiddleware(routes http.Handler) http.Handler {
	return Chain(routes, a.logging, a.recoverer, crossOriginProtection)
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

func debugPanic(http.ResponseWriter, *http.Request) { panic("boom") }

// health answers 200 while the store responds within healthPingTimeout, else 503.
func (a *API) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), healthPingTimeout)
	defer cancel()
	if err := a.store.Ping(ctx); err != nil {
		a.logger.Warn("health", "err", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "degraded", "db": "down"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "db": "up"})
}
