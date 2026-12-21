package httpapi

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/ductvh-3178/golib/internal/catalog"
)

type bookJSON struct {
	ID        int    `json:"id"`
	ISBN      string `json:"isbn"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Year      int    `json:"year"`
	Copies    int    `json:"copies"`
	Available int    `json:"available"`
}

func toBookJSON(b catalog.Book) bookJSON {
	return bookJSON{ID: b.ID, ISBN: b.ISBN, Title: b.Title, Author: b.Author, Year: b.Year, Copies: b.Copies, Available: b.Available}
}

type newBookJSON struct {
	ISBN   string `json:"isbn"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
	Copies int    `json:"copies"`
}

func (a *API) listBooks(w http.ResponseWriter, r *http.Request) {
	books, err := a.store.ListBooks(r.Context())
	if err != nil {
		a.writeStoreError(w, r, err)
		return
	}
	out := make([]bookJSON, len(books))
	for i, b := range books {
		out[i] = toBookJSON(b)
	}
	writeJSON(w, http.StatusOK, out)
}

// pathID reads the {id} wildcard, answering 400 when it is not a positive integer.
func pathID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "id must be a positive integer")
		return 0, false
	}
	return id, true
}

func (a *API) getBook(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	b, err := a.store.GetBook(r.Context(), id)
	if err != nil {
		a.writeStoreError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toBookJSON(b))
}

// createBook adds a book; copies defaults to 1 and every copy starts on the shelf.
func (a *API) createBook(w http.ResponseWriter, r *http.Request) {
	var in newBookJSON
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if !catalog.IsISBN13(in.ISBN) {
		writeError(w, http.StatusBadRequest, "isbn must have 13 digits")
		return
	}
	if in.Copies < 0 {
		writeError(w, http.StatusBadRequest, "copies must not be negative")
		return
	}
	if in.Copies == 0 {
		in.Copies = 1
	}
	b, err := a.store.CreateBook(r.Context(), catalog.Book{
		ISBN: in.ISBN, Title: in.Title, Author: in.Author, Year: in.Year, Copies: in.Copies, Available: in.Copies,
	})
	if err != nil {
		a.writeStoreError(w, r, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/books/%d", b.ID))
	writeJSON(w, http.StatusCreated, toBookJSON(b))
}
