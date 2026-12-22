package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// ChiRoutes registers the same endpoints and handlers as Routes on a chi
// router. chi sets the request's path values, so r.PathValue works unchanged.
func (a *API) ChiRoutes() *chi.Mux {
	r := chi.NewRouter()
	r.Get("/health", a.health)
	r.Get("/books", a.listBooks)
	r.Get("/books/{id}", a.getBook)
	r.With(a.requireKey).Post("/books", a.createBook)
	r.With(a.requireKey).Post("/books/import", a.importBooks)
	r.With(a.requireKey).Delete("/books/{id}", a.deleteBook)
	r.With(a.requireKey).Post("/loans", a.createLoan)
	r.Post("/events", a.handleEvent)
	r.Get("/debug/panic", debugPanic)
	r.Route("/admin", func(r chi.Router) {
		r.Use(a.requireKey)
		r.Get("/stats", a.stats)
		r.Delete("/books/{id}", a.deleteBook)
	})
	return r
}

// ChiHandler is ChiRoutes behind the middleware Handler uses.
func (a *API) ChiHandler() http.Handler { return a.withMiddleware(a.ChiRoutes()) }
