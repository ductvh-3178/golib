package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/ductvh-3178/golib/internal/catalog"
)

const (
	maxCopies = 1000
	maxYear   = 9999
)

// createBookReq is the body of POST /books. Genre is optional: fiction when empty.
type createBookReq struct {
	ISBN   string `json:"isbn"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
	Genre  string `json:"genre"`
	Copies int    `json:"copies"`
}

// validate reports, by JSON field name, every rule the request breaks.
func (req createBookReq) validate() map[string]string {
	fields := make(map[string]string)
	if !catalog.IsISBN13(req.ISBN) {
		fields["isbn"] = "phải gồm đúng 13 chữ số"
	}
	if strings.TrimSpace(req.Title) == "" {
		fields["title"] = "không được để trống"
	}
	if req.Copies < 1 || req.Copies > maxCopies {
		fields["copies"] = fmt.Sprintf("phải từ 1 đến %d", maxCopies)
	}
	if strings.ContainsRune(req.Title, 0) {
		fields["title"] = "không được chứa ký tự NUL"
	}
	if strings.ContainsRune(req.Author, 0) {
		fields["author"] = "không được chứa ký tự NUL"
	}
	if req.Year < 0 {
		fields["year"] = "không được âm"
	} else if req.Year > maxYear {
		fields["year"] = fmt.Sprintf("không được quá %d", maxYear)
	}
	var g catalog.Genre
	if req.Genre != "" && g.UnmarshalText([]byte(req.Genre)) != nil {
		fields["genre"] = "phải là fiction, science, history hoặc tech"
	}
	return fields
}

// book is the valid request as a new book with every copy on the shelf.
func (req createBookReq) book() catalog.Book {
	var g catalog.Genre
	if req.Genre != "" {
		g.UnmarshalText([]byte(req.Genre))
	}
	return catalog.Book{ISBN: req.ISBN, Title: strings.TrimSpace(req.Title), Author: req.Author, Year: req.Year,
		Genre: g, Copies: req.Copies, Available: req.Copies}
}

func (a *API) listBooks(w http.ResponseWriter, r *http.Request) {
	books, err := a.store.ListBooks(r.Context())
	if err != nil {
		a.writeStoreError(w, r, err)
		return
	}
	if books == nil {
		books = []catalog.Book{}
	}
	writeJSON(w, http.StatusOK, books)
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
	writeJSON(w, http.StatusOK, b)
}

func (a *API) createBook(w http.ResponseWriter, r *http.Request) {
	var req createBookReq
	if err := a.decode(w, r, &req); err != nil {
		writeRequestError(w, err)
		return
	}
	if fields := req.validate(); len(fields) > 0 {
		writeFieldErrors(w, fields)
		return
	}
	b, err := a.store.CreateBook(r.Context(), req.book())
	if err != nil {
		a.writeStoreError(w, r, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/books/%d", b.ID))
	writeJSON(w, http.StatusCreated, b)
}
