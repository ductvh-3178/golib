package httpapi

import "net/http"

type statsJSON struct {
	Books     int `json:"books"`
	Copies    int `json:"copies"`
	Available int `json:"available"`
	OnLoan    int `json:"on_loan"`
}

// adminRoutes are the librarian's endpoints, relative to wherever they are
// mounted. Callers put them behind requireKey.
func (a *API) adminRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /stats", a.stats)
	mux.HandleFunc("DELETE /books/{id}", a.deleteBook)
	return mux
}

func (a *API) stats(w http.ResponseWriter, r *http.Request) {
	books, err := a.store.ListBooks(r.Context())
	if err != nil {
		a.writeStoreError(w, r, err)
		return
	}
	s := statsJSON{Books: len(books)}
	for _, b := range books {
		s.Copies += b.Copies
		s.Available += b.Available
	}
	s.OnLoan = s.Copies - s.Available
	writeJSON(w, http.StatusOK, s)
}

// deleteBook removes a book with every copy on the shelf and answers 204.
func (a *API) deleteBook(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := a.store.DeleteBook(r.Context(), id); err != nil {
		a.writeStoreError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
